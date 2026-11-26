import json
import logging
import re
import subprocess
import time
from packaging import version
from pathlib import Path

import pytest
import yaml

logger = logging.getLogger(__name__)

SCHEDULE_MESSAGE_RE = re.compile(
    r"(scheduled|cancel|extend|start|stop)",
    re.IGNORECASE
)

QUOTA_HEADER_RE = re.compile(r"CONFIG_NAME\s+QUOTA\s+REMAINING_ALLOWANCE")
QUOTA_ROW_RE = re.compile(r"^\S+\s+-?\d+\s+-?\d+\s*$", re.MULTILINE)
DATE_RE = r"\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z| ?[A-Z]{2,5}|[+-]\d{2}:?\d{2})?"
VECU_SCHEDULE_DATE_RE = re.compile(DATE_RE, re.MULTILINE)
VECU_AUTO_STOP_RE = re.compile(
    rf"🕒 Automatic vECU STOP scheduled at:\s*{DATE_RE}",
    re.MULTILINE,
)






def test_vecucli_00_show_version_client(vecu_cli_path, metadata):
    result = subprocess.run([vecu_cli_path, "version", "--client"], stdout=subprocess.PIPE, text=True, check=True)
    logger.info(f"vecu cli version used for testing: {result.stdout}")
    metadata['version_client'] = result.stdout

def test_vecucli_01_config_setproject(vecu_cli_path, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "config", "set-project", backend_url_configured], capture_output=True, text=True, check=True)
    logger.info(result.stdout)

def test_vecucli_02_show_version(vecu_cli_path, metadata, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "version"], stdout=subprocess.PIPE, text=True, check=True)
    logger.info(f"versions used for testing: {result.stdout}")
    metadata['versions'] = result.stdout

def test_vecucli_03_vecuconfig_create(vecu_cli_path, vecuconfig_name, vecu_vecuconfig_path, backend_url_configured):
    logger.info(f"Creating vecuconfig '{vecuconfig_name}' from file: {vecu_vecuconfig_path}")
    result = subprocess.run([vecu_cli_path, "vecuconfig", "create", vecuconfig_name, vecu_vecuconfig_path], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecuconfig_name in result.stdout, f"vecuconfig '{vecuconfig_name}' was not created. One reason could be that selected value for 'vecuTemplate' dependency from 'vecuconfig.yaml' doesn't exist."

def test_vecucli_04_create(vecu_cli_path, vecu_name, vecuconfig_name, vecu_partition_to_start, metadata, backend_url_configured):
    start_time = time.time()
    result = subprocess.run([vecu_cli_path, "create", vecu_name, "--config", vecuconfig_name, "-p", vecu_partition_to_start], capture_output=True, text=True, check=True)
    end_time = time.time()
    logger.info(result.stdout)
    logger.info(f"Time taken to create vecu using cli: {end_time - start_time:.2f} seconds")
    metadata['timing']['create'] = f"{end_time - start_time:.2f} seconds"
    assert vecu_partition_to_start in result.stdout, f"failed to create vecu using {vecu_partition_to_start} partition/(s)"

def test_vecucli_05_id(vecu_cli_path, vecu_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "id" , vecu_name], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    pattern = r'[a-z0-9]{4}$'
    assert re.search(pattern, result.stdout), f"vecu id for {vecu_name} not exist"

def test_vecucli_06_list(vecu_cli_path, vecu_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "list"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecu_name in result.stdout, f"{vecu_name} not found in the list"

    # Split output into lines and find the first non-empty line (usually the header)
    lines = [line for line in result.stdout.splitlines() if line.strip()]
    assert lines, "No output lines found"

    header_columns = lines[0].split()
    assert len(header_columns) == 6, f"Expected 6 columns, but found {len(header_columns)}: {header_columns}"

def test_vecucli_07_partition_list(vecu_cli_path, vecu_name, vecu_partition_to_start, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "partition", "list", vecu_name], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert "bastion" in result.stdout, f"Expected 'bastion' in vecu partition list output, got: {result.stdout}"
    assert vecu_partition_to_start in result.stdout, f"Expected '{vecu_partition_to_start}' in vecu partition list output, got: {result.stdout}"

def test_vecucli_08_partition_exec(vecu_cli_path, vecu_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "partition", "exec", vecu_name, "bastion", "--", "hostname"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert "bastion" in result.stdout, f"Expected 'bastion' in hostname, got: {result.stdout}"

def test_vecucli_09_partition_logs(vecu_cli_path, vecu_name, vecu_partition_to_start, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "partition", "logs", vecu_name, vecu_partition_to_start], capture_output=True, text=True, check=True)
    logger.info(result.stdout)

def test_vecucli_10_partition_stop(vecu_cli_path, vecu_name, vecu_partition_to_start, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "partition", "stop", vecu_name, vecu_partition_to_start], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    lst = subprocess.run([vecu_cli_path, "partition", "list", vecu_name], capture_output=True, text=True, check=True).stdout
    logger.info(lst)

def test_vecucli_11_partition_start(vecu_cli_path, vecu_name, vecu_partition_to_start, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "partition", "start", vecu_name, vecu_partition_to_start], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    lst = subprocess.run([vecu_cli_path, "partition", "list", vecu_name], capture_output=True, text=True, check=True).stdout
    logger.info(lst)

def test_vecucli_12_devspace_init_device_vecuconfig(vecu_cli_path, vecuconfig_name, vecu_partition_to_start, tmp_path, backend_url_configured):
    subprocess.run([vecu_cli_path, "devspace", "init", "device", vecuconfig_name], check=True, cwd=tmp_path)
    devspace_file = tmp_path / 'devspace.yaml'
    assert devspace_file.exists()

    yaml_data = yaml.safe_load(devspace_file.read_text())
    logger.info(yaml_data)

    dev_section = yaml_data.get("dev", {})
    assert "bastion" in dev_section, f"Expected 'bastion' in devspace.yaml, got: {yaml_data}"
    assert vecu_partition_to_start in dev_section, f"Expected '{vecu_partition_to_start}' in devspace.yaml, got: {yaml_data}"

def test_vecucli_13_devspace_init_device_vecuname(vecu_cli_path, vecu_name, vecu_partition_to_start, tmp_path, backend_url_configured):
    subprocess.run([vecu_cli_path, "devspace", "init", "device", "--vecu", vecu_name], check=True, cwd=tmp_path)
    devspace_file = tmp_path / 'devspace.yaml'
    assert devspace_file.exists()

    yaml_data = yaml.safe_load(devspace_file.read_text())
    logger.info(yaml_data)

    dev_section = yaml_data.get("dev", {})
    assert "bastion" in dev_section, f"Expected 'bastion' in devspace.yaml, got: {yaml_data}"
    assert vecu_partition_to_start in dev_section, f"Expected '{vecu_partition_to_start}' in devspace.yaml, got: {yaml_data}"

def test_vecucli_14_devspace_init_device_invalid_usage(vecu_cli_path, vecuconfig_name, vecu_name, backend_url_configured):
    res = subprocess.run([vecu_cli_path, "devspace", "init", "device", vecuconfig_name, "--vecu", vecu_name], check=False)
    assert res.returncode !=0

def test_vecucli_15_stop(vecu_cli_path, vecu_name, metadata, backend_url_configured):
    start_time = time.time()
    result = subprocess.run([vecu_cli_path, "stop", vecu_name], capture_output=True, text=True, check=True)
    end_time = time.time()
    logger.info(result.stdout)
    logger.info(f"Time taken to stop vecu using cli: {end_time - start_time:.2f} seconds")
    metadata['timing']['stop'] = f"{end_time - start_time:.2f} seconds"

def test_vecucli_16_schedule_start(vecu_cli_path, vecu_name, metadata, backend_url_configured):
    start_time = time.time()
    subprocess.run([vecu_cli_path, "schedule", vecu_name, "--task", "start", "--time", "in:10s"], capture_output=True, text=True, check=True)
    metadata['timing']['schedule_start'] = f"{time.time() - start_time:.2f} seconds"
    deadline = time.time() + 120
    while time.time() < deadline:
        time.sleep(10)
        for line in subprocess.run([vecu_cli_path, "list"], capture_output=True, text=True, check=True).stdout.splitlines():
            if re.match(rf"^{re.escape(vecu_name)}\s+Active", line):
                logger.info(f"vECU status line: {line.strip()}")
                return
    assert False, f"vECU '{vecu_name}' did not transition to Active within 120s after scheduled start"

def test_vecucli_17_schedule_extend(vecu_cli_path, vecu_name, backend_url_configured):
    # Schedule a stop first — extend requires an existing stop task
    result = subprocess.run([vecu_cli_path, "schedule", vecu_name, "--task", "stop", "--time", "in:2m"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert f"Schedule stop request sent for vECU {vecu_name}" in result.stdout

    result = subprocess.run([vecu_cli_path, "schedule", vecu_name, "--task", "extend", "--time", "5m"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert f"Schedule extend request sent for vECU {vecu_name}" in result.stdout

def test_vecucli_18_schedule_cancel(vecu_cli_path, vecu_name, backend_url_configured):
    # Schedule a stop 30s in the future so there is a pending stop task to cancel
    result = subprocess.run([vecu_cli_path, "schedule", vecu_name, "--task", "stop", "--time", "in:30s"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert f"Schedule stop request sent for vECU {vecu_name}" in result.stdout

    # Cancel the pending scheduled stop immediately
    result = subprocess.run([vecu_cli_path, "schedule", vecu_name, "--task", "cancel"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert f"Schedule cancel request sent for vECU {vecu_name}" in result.stdout

    # Wait past the original trigger time to confirm the vECU did not stop
    time.sleep(35)
    for line in subprocess.run([vecu_cli_path, "list"], capture_output=True, text=True, check=True).stdout.splitlines():
        if re.match(rf"^{re.escape(vecu_name)}\s+Inactive", line):
            assert False, f"vECU '{vecu_name}' became Inactive after cancel — cancel did not work"
    logger.info(f"vECU '{vecu_name}' remained Active after scheduled stop was cancelled")

def test_vecucli_19_schedule_stop(vecu_cli_path, vecu_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "schedule", vecu_name, "--task", "stop", "--time", "in:10s"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert f"Schedule stop request sent for vECU {vecu_name}" in result.stdout
    time.sleep(15)
    for line in subprocess.run([vecu_cli_path, "list"], capture_output=True, text=True, check=True).stdout.splitlines():
        if re.match(rf"^{re.escape(vecu_name)}\s+Inactive", line):
            logger.info(f"vECU status line: {line.strip()}")
            return
    assert False, f"vECU '{vecu_name}' did not transition to Inactive after scheduled stop"

def test_vecucli_20_start(vecu_cli_path, vecu_name, metadata, backend_url_configured):
    start_time = time.time()
    result = subprocess.run([vecu_cli_path, "start", vecu_name], capture_output=True, text=True, check=True)
    end_time = time.time()
    logger.info(result.stdout)
    if "STOP scheduled at" in result.stdout:
        assert VECU_AUTO_STOP_RE.search(result.stdout), (
            "Invalid auto-stop line format in vecu start output.\n"
            f"STDOUT:\n{result.stdout}\n"
            f"STDERR:\n{result.stderr}\n"
        )
    logger.info(f"Time taken to start vecu using cli: {end_time - start_time:.2f} seconds")
    metadata['timing']['start'] = f"{end_time - start_time:.2f} seconds"

def test_vecucli_21_delete(vecu_cli_path, vecu_name, metadata, backend_url_configured):
    start_time = time.time()
    result = subprocess.run([vecu_cli_path, "delete", vecu_name], capture_output=True, text=True, check=True)
    end_time = time.time()
    logger.info(result.stdout)
    logger.info(f"Time taken to delete vecu using cli: {end_time - start_time:.2f} seconds")
    metadata['timing']['delete'] = f"{end_time - start_time:.2f} seconds"
    result_vecu_list = subprocess.run([vecu_cli_path, "list"], capture_output=True, text=True, check=True)
    assert vecu_name not in result_vecu_list.stdout

def test_vecucli_22_vecuconfig_get(vecu_cli_path, vecuconfig_name, vecuconfig_version, vecu_vecuconfig_path, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "get", vecuconfig_name, "--version", vecuconfig_version], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecu_vecuconfig_path.read_text() == result.stdout

def test_vecucli_23_vecuconfig_list_table(vecu_cli_path, vecuconfig_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "list"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecuconfig_name in result.stdout, f"{vecuconfig_name} not found in the table"
    # Split output into lines and find the first non-empty line (usually the header)
    lines = [line for line in result.stdout.splitlines() if line.strip()]
    assert lines, "No output lines found"
    assert "NAME" in result.stdout and "VERSION" in result.stdout, "Table headers missing"
    header_columns = lines[0].split()
    assert len(header_columns) == 7, f"Expected 7 columns, but found {len(header_columns)}: {header_columns}"

def test_vecucli_23_vecuconfig_list_table_all_versions(vecu_cli_path, vecuconfig_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "list", "--all"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecuconfig_name in result.stdout, f"{vecuconfig_name} not found in the table"
    # Split output into lines and find the first non-empty line (usually the header)
    lines = [line for line in result.stdout.splitlines() if line.strip()]
    assert lines, "No output lines found"
    assert "NAME" in result.stdout and "VERSION" in result.stdout, "Table headers missing"
    header_columns = lines[0].split()
    assert len(header_columns) == 7, f"Expected 7 columns, but found {len(header_columns)}: {header_columns}"

def test_vecucli_24_vecuconfig_list_table_existing_config(vecu_cli_path, vecuconfig_list_existing_config, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "list", vecuconfig_list_existing_config], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecuconfig_list_existing_config in result.stdout, f"{vecuconfig_list_existing_config} not found in the table"
    # Split output into lines and find the first non-empty line (usually the header)
    lines = [line for line in result.stdout.splitlines() if line.strip()]
    assert lines, "No output lines found"
    assert "NAME" in result.stdout and "VERSION" in result.stdout, "Table headers missing"
    header_columns = lines[0].split()
    assert len(header_columns) == 7, f"Expected 7 columns, but found {len(header_columns)}: {header_columns}"

def test_vecucli_25_vecuconfig_list_table_existing_config_all_versions(vecu_cli_path, vecuconfig_list_existing_config, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "list", vecuconfig_list_existing_config, "--all"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecuconfig_list_existing_config in result.stdout, f"{vecuconfig_list_existing_config} not found in the table"
    # Split output into lines and find the first non-empty line (usually the header)
    lines = [line for line in result.stdout.splitlines() if line.strip()]
    assert lines, "No output lines found"
    assert "NAME" in result.stdout and "VERSION" in result.stdout, "Table headers missing"
    header_columns = lines[0].split()
    assert len(header_columns) == 7, f"Expected 7 columns, but found {len(header_columns)}: {header_columns}"

def test_vecucli_26_vecuconfig_list_json(vecu_cli_path, vecuconfig_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "list", "--output", "json"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecuconfig_name in result.stdout, f"{vecuconfig_name} not found in json"

def test_vecucli_27_vecuconfig_list_json_all_versions(vecu_cli_path, vecuconfig_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "list", "--output", "json", "--all"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecuconfig_name in result.stdout, f"{vecuconfig_name} not found in json"

def test_vecucli_28_vecuconfig_list_json_existing_config(vecu_cli_path, vecuconfig_list_existing_config, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "list", vecuconfig_list_existing_config, "--output", "json", "--all"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecuconfig_list_existing_config in result.stdout, f"{vecuconfig_list_existing_config} not found in json"

def test_vecucli_29_vecuconfig_list_json_existing_config_all_versions(vecu_cli_path, vecuconfig_list_existing_config, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "list", vecuconfig_list_existing_config, "--output", "json", "--all"], capture_output=True, text=True, check=True)
    logger.info(result.stdout)
    assert vecuconfig_list_existing_config in result.stdout, f"{vecuconfig_list_existing_config} not found in json"

def test_vecucli_30_vecuconfig_list_json_output_validate_latest_version(vecu_cli_path, backend_url_configured):
    result_latest_versions = subprocess.run([vecu_cli_path, "vecuconfig", "list", "-o", "json"], capture_output=True, text=True, check=True)
    assert result_latest_versions.stdout.strip(), "No output from vecuconfig list"
    logger.info(result_latest_versions.stdout)
    latest_configs = json.loads(result_latest_versions.stdout)
    result_all_versions = subprocess.run([vecu_cli_path, "vecuconfig", "list", "--all" , "-o", "json"], capture_output=True, text=True, check=True)
    assert result_all_versions.stdout.strip(), "No output from vecuconfig list --all"
    all_configs = json.loads(result_all_versions.stdout)
    latest_versions_by_config = {}
    for config in all_configs:
        config_name = config["configName"]
        versions = config.get("versions", [])
        if versions:
            latest = max(versions, key=lambda v: version.parse(v["version"]))
            latest_versions_by_config[config_name] = latest
    for config in latest_configs:
        config_name = config["configName"]
        versions = config.get("versions", [])
        expected_latest = latest_versions_by_config.get(config_name)
        assert len(versions) == 1, f"{config_name} should have only one version listed"
        assert expected_latest is not None, f"{config_name} not found in all versions"
        assert versions[0]["version"] == expected_latest["version"], (
            f"{config_name} does not have the latest version: "
            f"expected {expected_latest['version']}, got {versions[0]['version']}"
        )

def test_vecucli_31_create_with_more_than_25_characters(vecu_cli_path, vecu_name, vecuconfig_name, backend_url_configured):
    vecu_name = vecu_name + "-append-more-characters-to-vecu-name"
    result = subprocess.run([vecu_cli_path, "create", vecu_name, "--config", vecuconfig_name], capture_output=True, text=True, check=False)
    logger.info(result.stdout)
    logger.info(result.stderr)
    if result.returncode == 0:
        result_delete = subprocess.run([vecu_cli_path, "delete", vecu_name], capture_output=True, text=True, check=True)
        logger.info(result_delete.stdout)
    assert result.returncode !=0
    assert "String should have at most 25 characters" in result.stderr

def test_vecucli_32_create_with_less_than_3_characters(vecu_cli_path, vecu_name, vecuconfig_name, backend_url_configured):
    vecu_name = vecu_name[:2]
    result = subprocess.run([vecu_cli_path, "create", vecu_name, "--config", vecuconfig_name], capture_output=True, text=True, check=False)
    logger.info(result.stdout)
    logger.info(result.stderr)
    if result.returncode == 0:
        result_delete = subprocess.run([vecu_cli_path, "delete", vecu_name], capture_output=True, text=True, check=True)
        logger.info(result_delete.stdout)
    assert result.returncode !=0
    assert "String should have at least 3 characters" in result.stderr

def test_vecucli_33_vecuconfig_get_quota(vecu_cli_path, vecuconfig_name, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "get-quota", vecuconfig_name], capture_output=True, text=True, check=True)
    out, err = result.stdout, result.stderr
    logger.info(out)

    assert vecuconfig_name in out, f"{vecuconfig_name} not found"
    assert QUOTA_HEADER_RE.search(out), f"Missing quota table header.\nSTDOUT:\n{out}\nSTDERR:\n{err}\n"
    assert QUOTA_ROW_RE.search(out), f"Missing any quota rows.\nSTDOUT:\n{out}\nSTDERR:\n{err}\n"

def test_vecucli_34_vecuconfig_get_quota_all(vecu_cli_path, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "get-quota"], capture_output=True, text=True, check=True)
    out, err = result.stdout, result.stderr
    logger.info(out)

    assert "DefaultQuotaForVecuConfigs:" in out, f"Missing DefaultQuotaForVecuConfigs.\nSTDOUT:\n{out}\nSTDERR:\n{err}\n"
    assert "QuotaForCustomConfigurationVecus:" in out, f"Missing QuotaForCustomConfigurationVecus.\nSTDOUT:\n{out}\nSTDERR:\n{err}\n"
    assert "QuotasForEachVecuConfig:" in out, f"Missing QuotasForEachVecuConfig.\nSTDOUT:\n{out}\nSTDERR:\n{err}\n"
    assert QUOTA_HEADER_RE.search(out), f"Missing quota table header.\nSTDOUT:\n{out}\nSTDERR:\n{err}\n"
    assert QUOTA_ROW_RE.search(out), f"Missing any quota rows.\nSTDOUT:\n{out}\nSTDERR:\n{err}\n"

def test_vecucli_35_vecuconfig_delete(vecu_cli_path, vecuconfig_name, vecuconfig_version, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "vecuconfig", "delete", vecuconfig_name, "--version", vecuconfig_version], check=True)
    logger.info(result.stdout)
    result_vecuconfig_list = subprocess.run([vecu_cli_path, "vecuconfig", "list"], capture_output=True, text=True, check=True)
    assert vecuconfig_name not in result_vecuconfig_list.stdout

def test_vecucli_36_create_from_file(vecu_cli_path, vecu_name, vecu_vecuconfig_path, metadata, backend_url_configured):
    start_time = time.time()
    result = subprocess.run([vecu_cli_path, "create", vecu_name, "--from-file", vecu_vecuconfig_path], capture_output=True, text=True, check=True)
    end_time = time.time()
    logger.info(result.stdout)
    logger.info(f"Time taken to create custom vecu from yaml file using cli: {end_time - start_time:.2f} seconds")
    metadata['timing']['create-from-file'] = f"{end_time - start_time:.2f} seconds"
    result_vecu_list = subprocess.run([vecu_cli_path, "list"], capture_output=True, text=True, check=True)
    assert vecu_name in result_vecu_list.stdout

def test_vecucli_37_delete_from_file(vecu_cli_path, vecu_name, metadata, backend_url_configured):
    start_time = time.time()
    result = subprocess.run([vecu_cli_path, "delete", vecu_name], capture_output=True, text=True, check=True)
    end_time = time.time()
    logger.info(result.stdout)
    logger.info(f"Time taken to delete custom vecu created from yaml file using cli: {end_time - start_time:.2f} seconds")
    metadata['timing']['delete-from-file'] = f"{end_time - start_time:.2f} seconds"
    result_vecu_list = subprocess.run([vecu_cli_path, "list"], capture_output=True, text=True, check=True)
    assert vecu_name not in result_vecu_list.stdout
