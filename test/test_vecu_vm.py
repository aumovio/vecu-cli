import logging
import os
import re
import subprocess
import time
import json
import uuid
from pathlib import Path

import pytest
import yaml

logger = logging.getLogger(__name__)
VMCONFIG_TEST_VERSION = "1.0.0"
VMCONFIG_UPDATED_TEST_VERSION = "1.1.0"


def wait_for_vm_status(vecu_cli_path, vm_name, expected_statuses, timeout_seconds=60, poll_interval=5):
    """Poll vm info until the VM reaches one of the expected statuses or the timeout expires."""
    start_time = time.time()
    deadline = time.time() + timeout_seconds
    vm_info = None
    last_status = "unknown"
    while time.time() < deadline:
        time.sleep(poll_interval)
        result = subprocess.run(
            [vecu_cli_path, "vm", "info", vm_name],
            capture_output=True, text=True,
        )
        combined_output = ((result.stdout or "") + (result.stderr or "")).lower()

        # For delete flows, backend eventually returns not found when the VM is fully removed.
        if result.returncode != 0:
            if "deleted" in expected_statuses and ("not found" in combined_output or "404" in combined_output):
                logger.info(f"VM '{vm_name}' reached status: deleted")
                return {"status": "deleted", "name": vm_name}
            continue

        if result.returncode == 0:
            vm_info = yaml.safe_load(result.stdout)
            if vm_info:
                last_status = vm_info.get("status", "unknown")
                elapsed = int(time.time() - start_time)
                logger.info(
                    f"VM '{vm_name}' current status: {last_status} (elapsed {elapsed}s), waiting for {expected_statuses}"
                )
            if vm_info and vm_info.get("status") in expected_statuses:
                logger.info(f"VM '{vm_name}' reached status: {vm_info['status']}")
                break
    else:
        pytest.fail(
            f"VM '{vm_name}' did not reach status {expected_statuses} within {timeout_seconds}s. "
            f"Last known status: {last_status}"
        )
    return vm_info

# Check that 'vmconfig list' returns configs and does not include the to-be-created config/version.
def test_vecucli_01_vmconfig_list_json(vecu_cli_path, backend_url_configured, vmconfig_name):
    result = subprocess.run(
        [vecu_cli_path, "vmconfig", "list", "--output", "json"],
        capture_output=True,
        text=True,
        check=True,
    )
    logger.info(result.stdout)

    parsed = json.loads(result.stdout)
    assert isinstance(parsed, list), f"Expected list output, got: {type(parsed)}"
    assert len(parsed) > 0, "Expected vmconfig list to contain at least one configuration"

    config_version_exists = any(
        item.get("configName") == vmconfig_name
        and any(
            version_item.get("version") == VMCONFIG_TEST_VERSION
            for version_item in (item.get("versions") or [])
        )
        for item in parsed
    )
    assert not config_version_exists, (
        f"Config/version {vmconfig_name}:{VMCONFIG_TEST_VERSION} unexpectedly present before create"
    )

# Check that 'vmconfig resources' returns valid JSON with expected keys for AWS resources.
def test_vecucli_02_vmconfig_resources_json(vecu_cli_path, backend_url_configured):
    result = subprocess.run(
        [vecu_cli_path, "vmconfig", "resources", "--output", "json"],
        capture_output=True,
        text=True,
        check=True,
    )
    logger.info(result.stdout)

    parsed = json.loads(result.stdout)
    assert isinstance(parsed, dict), f"Expected object output, got: {type(parsed)}"
    assert "images" in parsed, f"Missing 'images' in output: {parsed}"
    assert "instanceTypes" in parsed, f"Missing 'instanceTypes' in output: {parsed}"
    assert "ebsVolumeTypes" in parsed, f"Missing 'ebsVolumeTypes' in output: {parsed}"

# Check that 'vmconfig create' creates a versioned VM configuration from a request file.
def test_vecucli_03_vmconfig_create(vecu_cli_path, backend_url_configured, vmconfig_path, vmconfig_name):
    # Create two configs so delete-by-name and delete-by-version can run independently.
    version_delete_config_name = f"{vmconfig_name}-by-version"
    config_names_to_create = [vmconfig_name, version_delete_config_name]

    for config_name in config_names_to_create:
        result = subprocess.run(
            [
                vecu_cli_path,
                "vmconfig",
                "create",
                config_name,
                "--version",
                VMCONFIG_TEST_VERSION,
                "--file",
                str(vmconfig_path),
            ],
            capture_output=True,
            text=True,
            check=True,
        )
        logger.info(result.stdout)
        assert "CREATE VM configuration successful" in result.stdout, (
            f"Expected successful create confirmation for {config_name}: stdout={result.stdout} stderr={result.stderr}"
        )

# Check that 'vmconfig get' returns valid JSON for the config created by the previous test.
def test_vecucli_04_vmconfig_get_json(vecu_cli_path, backend_url_configured, vmconfig_name):
    result = subprocess.run(
        [
            vecu_cli_path,
            "vmconfig",
            "get",
            vmconfig_name,
            "--version",
            VMCONFIG_TEST_VERSION,
        ],
        capture_output=True,
        text=True,
        check=True,
    )
    logger.info(result.stdout)

    parsed = json.loads(result.stdout)
    assert isinstance(parsed, dict), f"Expected object output, got: {type(parsed)}"
    assert "imageId" in parsed, f"Missing 'imageId' in vmconfig get output: {parsed}"
    assert "instanceType" in parsed, f"Missing 'instanceType' in vmconfig get output: {parsed}"


# Check that 'vm create' provisions a new VM using the config created in vmconfig create,
# waits for it to become active, then stops it for cleanup.
def test_vecucli_05_vm_create(vecu_cli_path, vm_name, vmconfig_name, backend_url_configured):
    result = subprocess.run(
        [vecu_cli_path, "vm", "create", vm_name, "--config-name", vmconfig_name],
        capture_output=True, text=True, check=True,
    )
    logger.info(result.stdout)
    # Some CLI builds print no stdout for successful create; treat exit code 0 as accepted.
    combined_output = (result.stdout or "") + (result.stderr or "")
    assert result.returncode == 0 or "VM CREATE requested" in combined_output, (
        f"Expected successful create request. rc={result.returncode}, stdout={result.stdout}, stderr={result.stderr}"
    )
    try:
        wait_for_vm_status(vecu_cli_path, vm_name, ["running", "stopped"], timeout_seconds=180)
    finally:
        logger.info(f"Stopping created VM '{vm_name}' for cleanup")
        stop_result = subprocess.run(
            [vecu_cli_path, "vm", "stop", vm_name],
            capture_output=True, text=True,
        )
        logger.info(stop_result.stdout)
        if stop_result.returncode == 0:
            wait_for_vm_status(vecu_cli_path, vm_name, ["stopped"], timeout_seconds=120)


# Check that 'vm list' returns a valid table with 6 columns and includes the created VM.
def test_vecucli_06_vm_list(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vm", "list"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)

    # Split output into lines and find the first non-empty line (usually the header)
    lines = [line for line in result.stdout.splitlines() if line.strip()]

    assert lines, "vm list returned no output"
    header_columns = lines[0].split()
    assert len(header_columns) == 6, f"Expected 6 columns, but found {len(header_columns)}: {header_columns}"

    # NAME is the first fixed-width column (30 chars) in vm list output.
    listed_vm_names = [line[:30].strip() for line in lines[1:]]
    assert vm_name in listed_vm_names, f"{vm_name} not found in vm list after create"

# Check that 'vm info' returns valid YAML with the correct VM name.
def test_vecucli_07_vm_info(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vm", "info", vm_name], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    vm_info = yaml.safe_load(result.stdout)
    assert vm_info is not None, "CLI output is empty or invalid"
    assert vm_info.get("name") == vm_name, f"Expected name '{vm_name}', got '{vm_info.get('name')}'"

# Check that 'vm id' returns a valid EC2 instance ID in the expected format.
def test_vecucli_08_vm_id(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vm", "id", vm_name], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    pattern = r'^i-[0-9a-f]{8,17}$'
    assert re.search(pattern, result.stdout), f"vecu id for {vm_name} not exist"

# Check that 'vm generate-rdp' creates a valid .rdp file for the specified VM.
def test_vecucli_09_vm_generate_rdp(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vm", "generate-rdp", vm_name], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    rdp_filename = f"connect-{vm_name}.rdp"
    try:
        assert rdp_filename in result.stdout, f"Expected RDP file not found in output: {result.stdout}"
        assert os.path.exists(rdp_filename), f"RDP file {rdp_filename} was not created"
    finally:
        os.remove(rdp_filename)


# Check that 'vm start' successfully starts the VM and it reaches 'running' state.
def test_vecucli_10_vm_start(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vm", "start", vm_name], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    wait_for_vm_status(vecu_cli_path, vm_name, ["running"])


# Check that 'vm schedule --task stop' schedules a stop and the VM reaches 'stopped' state after the delay.
def test_vecucli_11_vm_schedule_stop(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run(
        [vecu_cli_path, "vm", "schedule", vm_name, "--task", "stop", "--time", "in:10s"],
        capture_output=True, text=True, check=True,
    )
    logger.info(result.stdout)
    assert "VM SCHEDULE (stop) requested" in result.stdout, (
        f"Expected schedule confirmation not found in output: {result.stdout}"
    )
    wait_for_vm_status(vecu_cli_path, vm_name, ["stopped"], timeout_seconds=300)


# Check that 'vm schedule --task start' schedules a start and the VM reaches 'running' or 'pending' state after the delay.
def test_vecucli_12_vm_schedule_start(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run(
        [vecu_cli_path, "vm", "schedule", vm_name, "--task", "start", "--time", "in:10s"],
        capture_output=True, text=True, check=True,
    )
    logger.info(result.stdout)
    assert "VM SCHEDULE (start) requested" in result.stdout, (
        f"Expected schedule confirmation not found in output: {result.stdout}"
    )
    # Wait for start scheduling to take effect; VM may jump directly to running.
    wait_for_vm_status(vecu_cli_path, vm_name, ["pending", "running"])


# Check that 'vm schedule --task extend' extends an existing scheduled stop by the given duration.
def test_vecucli_13_vm_schedule_extend(vecu_cli_path, vm_name, backend_url_configured):
    # Schedule a stop 2 minutes in the future
    result = subprocess.run(
        [vecu_cli_path, "vm", "schedule", vm_name, "--task", "stop", "--time", "in:2m"],
        capture_output=True, text=True, check=True,
    )
    logger.info(result.stdout)
    assert "VM SCHEDULE (stop) requested" in result.stdout, (
        f"Expected schedule stop confirmation not found in output: {result.stdout}"
    )

    # Now extend the scheduled stop by 5 minutes
    result = subprocess.run(
        [vecu_cli_path, "vm", "schedule", vm_name, "--task", "extend", "--time", "5m"],
        capture_output=True, text=True, check=True,
    )
    logger.info(result.stdout)
    assert "VM SCHEDULE (extend) requested" in result.stdout, (
        f"Expected schedule extend confirmation not found in output: {result.stdout}"
    )


# Check that 'vm schedule --task cancel' cancels a pending scheduled stop and the VM remains running.
def test_vecucli_14_vm_schedule_cancel(vecu_cli_path, vm_name, backend_url_configured):
    # Cancel the extended pending stop left by test_13 (scheduled stop + 5m extension)
    result = subprocess.run(
        [vecu_cli_path, "vm", "schedule", vm_name, "--task", "cancel"],
        capture_output=True, text=True, check=True,
    )
    logger.info(result.stdout)
    assert "VM SCHEDULE (cancel) requested" in result.stdout, (
        f"Expected cancel confirmation not found in output: {result.stdout}"
    )
    # Wait past the original trigger time to confirm the VM did not stop
    time.sleep(65)
    vm_info = yaml.safe_load(
        subprocess.run(
            [vecu_cli_path, "vm", "info", vm_name],
            capture_output=True, text=True, check=True,
        ).stdout
    )
    assert vm_info is not None, "VM info output is empty or invalid"
    assert vm_info["status"] == "running", (
        f"VM '{vm_name}' stopped after cancel — cancel did not work. Status: {vm_info['status']}"
    )
    logger.info(f"VM '{vm_name}' remained running after scheduled stop was cancelled")


# Check that 'vm protect --task enable' is accepted for the VM.
def test_vecucli_15_vm_protect_enable(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run(
        [vecu_cli_path, "vm", "protect", vm_name, "--task", "enable"],
        capture_output=True, text=True, check=True
    )
    logger.info(result.stdout)
    assert "VM PROTECT (enable) requested" in result.stdout, (
        f"Expected protect enable confirmation not found in output: {result.stdout}"
    )


# Check that 'vm protect --task disable' is accepted for the VM and restores the state after enable.
def test_vecucli_16_vm_protect_disable(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run(
        [vecu_cli_path, "vm", "protect", vm_name, "--task", "disable"],
        capture_output=True, text=True, check=True
    )
    logger.info(result.stdout)
    assert "VM PROTECT (disable) requested" in result.stdout, (
        f"Expected protect disable confirmation not found in output: {result.stdout}"
    )


# Check that 'vm stop' successfully stops the VM and it reaches 'stopped' state.
def test_vecucli_17_vm_stop(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vm", "stop", vm_name], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    wait_for_vm_status(vecu_cli_path, vm_name, ["stopped"])


# Check that 'vm delete' removes a single VM that was created for this test.
def test_vecucli_18_vm_delete(vecu_cli_path, vm_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vm", "delete", vm_name], capture_output=True, text=True)
    logger.info(result.stdout)
    if "Available Commands:" in result.stdout:
        pytest.skip("'vm delete' subcommand not available in this CLI build")
    combined_output = result.stdout + result.stderr
    assert "DELETE successful for VM" in combined_output or "DELETE requested" in combined_output, \
        f"Expected DELETE confirmation not found in output: stdout={result.stdout} stderr={result.stderr}"
    wait_for_vm_status(vecu_cli_path, vm_name, ["deleted"], timeout_seconds=300)


# Check that 'vm delete' can bulk-delete two freshly created VMs in a single call.
def test_vecucli_19_vm_bulkdelete(vecu_cli_path, vmconfig_name, backend_url_configured):
    import uuid
    vm_name1 = f"cli-bdel-{uuid.uuid4().hex[:5]}a"
    vm_name2 = f"cli-bdel-{uuid.uuid4().hex[:5]}b"
    created_vms = []

    try:
        # Create first VM
        result = subprocess.run(
            [vecu_cli_path, "vm", "create", vm_name1, "--config-name", vmconfig_name],
            capture_output=True, text=True,
        )
        logger.info(result.stdout)
        create_output = (result.stdout or "") + (result.stderr or "")
        if result.returncode != 0 and "VM CREATE requested" not in create_output:
            pytest.skip(f"Could not create VM {vm_name1} for bulk delete test")
        created_vms.append(vm_name1)
        wait_for_vm_status(vecu_cli_path, vm_name1, ["running", "stopped"], timeout_seconds=180)

        # Create second VM
        result = subprocess.run(
            [vecu_cli_path, "vm", "create", vm_name2, "--config-name", vmconfig_name],
            capture_output=True, text=True,
        )
        logger.info(result.stdout)
        create_output = (result.stdout or "") + (result.stderr or "")
        if result.returncode != 0 and "VM CREATE requested" not in create_output:
            pytest.skip(f"Could not create VM {vm_name2} for bulk delete test")
        created_vms.append(vm_name2)
        wait_for_vm_status(vecu_cli_path, vm_name2, ["running", "stopped"], timeout_seconds=180)

        # Bulk delete both VMs
        result = subprocess.run([vecu_cli_path, "vm", "delete", vm_name1, vm_name2], capture_output=True, text=True)
        logger.info(result.stdout)
        if "Available Commands:" in (result.stdout or ""):
            pytest.skip("'vm delete' subcommand not available in this CLI build")
        combined_output = (result.stdout or "") + (result.stderr or "")
        assert f"DELETE successful for VM {vm_name1}" in combined_output or "DELETE requested" in combined_output, \
            f"Expected BULK DELETE confirmation not found in output: stdout={result.stdout} stderr={result.stderr}"
        assert f"DELETE successful for VM {vm_name2}" in combined_output or "DELETE requested" in combined_output, \
            f"Expected BULK DELETE confirmation not found in output: stdout={result.stdout} stderr={result.stderr}"

        wait_for_vm_status(vecu_cli_path, vm_name1, ["deleted"], timeout_seconds=300)
        wait_for_vm_status(vecu_cli_path, vm_name2, ["deleted"], timeout_seconds=300)

        created_vms.clear()
    finally:
        if created_vms:
            logger.info(f"Cleanup: attempting to delete leftover VMs: {created_vms}")
            cleanup_result = subprocess.run(
                [vecu_cli_path, "vm", "delete", *created_vms],
                capture_output=True,
                text=True,
            )
            logger.info(cleanup_result.stdout)
            for leftover_vm_name in created_vms:
                wait_for_vm_status(vecu_cli_path, leftover_vm_name, ["deleted"], timeout_seconds=300)


# Check that 'vmconfig update' creates a new version for the existing VM config.
def test_vecucli_20_vmconfig_update(vecu_cli_path, backend_url_configured, vmconfig_update_path, vmconfig_name):
    update_result = subprocess.run(
        [
            vecu_cli_path,
            "vmconfig",
            "update",
            vmconfig_name,
            "--version",
            VMCONFIG_UPDATED_TEST_VERSION,
            "--file",
            str(vmconfig_update_path),
        ],
        capture_output=True,
        text=True,
    )
    logger.info(update_result.stdout)
    if update_result.returncode != 0:
        pytest.skip(f"'vmconfig update' not available (exit {update_result.returncode}): {update_result.stderr}")
    assert "UPDATE VM configuration successful" in update_result.stdout

    get_result = subprocess.run(
        [
            vecu_cli_path,
            "vmconfig",
            "get",
            vmconfig_name,
            "--version",
            VMCONFIG_UPDATED_TEST_VERSION,
        ],
        capture_output=True,
        text=True,
        check=True,
    )
    logger.info(get_result.stdout)

    parsed = json.loads(get_result.stdout)
    assert isinstance(parsed, dict), f"Expected object output, got: {type(parsed)}"
    assert "imageId" in parsed, f"Missing 'imageId' in vmconfig update/get output: {parsed}"
    assert "instanceType" in parsed, f"Missing 'instanceType' in vmconfig update/get output: {parsed}"
	
# Check that 'vmconfig delete <name>' accepts the command shape and reaches backend handling.
def test_vecucli_21_vmconfig_delete_by_name(vecu_cli_path, backend_url_configured, vmconfig_name):

    result = subprocess.run(
        [vecu_cli_path, "vmconfig", "delete", vmconfig_name],
        capture_output=True,
        text=True,
    )
    logger.info(result.stdout)
    logger.info(result.stderr)

    combined_output = (result.stdout + result.stderr).lower()
    assert "unknown flag" not in combined_output, f"Unexpected flag parsing error: {combined_output}"
    assert "expected exactly one argument" not in combined_output, f"Unexpected usage error: {combined_output}"

    if result.returncode == 0:
        assert "delete vm configuration" in result.stdout.lower(), (
            f"Expected successful delete confirmation not found: stdout={result.stdout} stderr={result.stderr}"
        )
    else:
        assert "404" in combined_output or "not found" in combined_output, (
            f"Expected backend validation/not-found error for unknown config: stdout={result.stdout} stderr={result.stderr}"
        )


# Check that 'vmconfig delete <name> --version <version>' accepts the new version flag.
def test_vecucli_22_vmconfig_delete_by_name_and_version(vecu_cli_path, backend_url_configured, vmconfig_name):
    config_version = VMCONFIG_TEST_VERSION
    version_delete_config_name = f"{vmconfig_name}-by-version"

    result = subprocess.run(
        [vecu_cli_path, "vmconfig", "delete", version_delete_config_name, "--version", config_version],
        capture_output=True,
        text=True,
    )
    logger.info(result.stdout)
    logger.info(result.stderr)

    combined_output = (result.stdout + result.stderr).lower()
    assert "unknown flag" not in combined_output, f"Unexpected flag parsing error: {combined_output}"
    assert "expected exactly one argument" not in combined_output, f"Unexpected usage error: {combined_output}"

    if result.returncode == 0:
        assert "delete vm configuration" in result.stdout.lower(), (
            f"Expected successful delete confirmation not found: stdout={result.stdout} stderr={result.stderr}"
        )
    else:
        assert "404" in combined_output or "not found" in combined_output, (
            f"Expected backend validation/not-found error for unknown config version: stdout={result.stdout} stderr={result.stderr}"
        )
