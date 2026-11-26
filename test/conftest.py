import json
import logging
import os
import subprocess
import uuid
from pathlib import Path
import pytest
import yaml

logger = logging.getLogger(__name__)

def pytest_addoption(parser):
    parser.addoption("--vecu", action="store")


@pytest.fixture(scope="session", autouse=True)
def prepare_environment(metadata):
    metadata['timing'] = {}

    vecu_cli_config = Path.home() / ".vecu" / "config.json"
    vecu_cli_config_backup = Path.home() / ".vecu" / "config.json.backup"

    if vecu_cli_config.exists():
        vecu_cli_config.rename(vecu_cli_config_backup)

    yield

    if vecu_cli_config.exists():
        vecu_cli_config.unlink()
    if vecu_cli_config_backup.exists():
        vecu_cli_config_backup.rename(vecu_cli_config)


@pytest.fixture(scope="session")
def vecu_cli_path():
    return "vecu"


@pytest.fixture(scope="session")
def vecu_name(pytestconfig):
    vecu_name = pytestconfig.getoption("vecu")

    if vecu_name is None:
        # generate a vecu_name if none is given
        hostname_res = subprocess.run(["hostname"], capture_output=True, check=True, text=True)
        vecu_name = hostname_res.stdout.strip().rsplit("-", 2)[0]

    yield vecu_name


@pytest.fixture(scope="session")
def vecu_vecuconfig_path():
    return Path(__file__).parent.resolve() / Path("vecuconfig.yaml")


@pytest.fixture(scope="session")
def vecuconfig_name():
    yield f"vecucli-testconfig-{uuid.uuid4().hex[:4]}"


@pytest.fixture(scope="session")
def vecuconfig_version():
    yield "0.0.1"


@pytest.fixture(scope="session")
def vecu_partition_to_start():
    yield "licoos"


@pytest.fixture(scope="session")
def vecuconfig_list_existing_config():
    yield "ad_cockpit_hpc"

@pytest.fixture(scope="session")
def vmconfig_path():
    return Path(__file__).parent.resolve() / Path("test_vmconfig.yaml")

@pytest.fixture(scope="session")
def vmconfig_update_path():
    return Path(__file__).parent.resolve() / Path("test_vmconfig-update.yaml")

@pytest.fixture(scope="session")
def vm_name():
    yield f"testbench-cli-{uuid.uuid4().hex[:6]}"


@pytest.fixture(scope="session")
def vm_config_name():
    yield "test_config"


@pytest.fixture(scope="session")
def vmconfig_name():
    yield f"vmconfig-cli-{uuid.uuid4().hex[:8]}"


def _build_vmconfig_request_payload_for_update(vecu_cli_path):
    resources_result = subprocess.run(
        [vecu_cli_path, "vmconfig", "resources", "--output", "json"],
        capture_output=True,
        text=True,
        check=True,
    )
    resources = json.loads(resources_result.stdout)

    images = resources.get("images") or []
    instance_types = resources.get("instanceTypes") or []
    ebs_volume_types = resources.get("ebsVolumeTypes") or []

    image_id = next((item.get("id") for item in images if item.get("id")), None)
    instance_type = next((item.get("id") for item in instance_types if item.get("id")), None)
    volume_type = next((item.get("id") for item in ebs_volume_types if item.get("id")), None)

    if not image_id or not instance_type or not volume_type:
        pytest.skip("vmconfig resources did not provide image/instanceType/ebsVolumeType IDs")

    return {
        "imageId": image_id,
        "instanceType": instance_type,
        "description": "created by vecu-cli pytest",
        "blockDeviceMappings": [
            {
                "deviceName": "/dev/sda1",
                "ebs": {
                    "volumeSize": 120,
                    "volumeType": volume_type,
                },
            }
        ],
    }


@pytest.fixture(scope="module")
def vmconfig_for_update(vecu_cli_path, backend_url_configured, tmp_path_factory):
    config_name = f"cli-vmconfig-{uuid.uuid4().hex[:8]}"
    v1 = "v1.0.0"
    v2 = "v1.1.0"

    create_payload = _build_vmconfig_request_payload_for_update(vecu_cli_path)
    create_file = tmp_path_factory.mktemp("vmconfig") / "create_vmconfig.yaml"
    create_file.write_text(yaml.safe_dump(create_payload), encoding="utf-8")

    subprocess.run(
        [
            vecu_cli_path,
            "vmconfig",
            "create",
            config_name,
            "--version",
            v1,
            "--file",
            str(create_file),
        ],
        capture_output=True,
        text=True,
        check=True,
    )

    yield {
        "name": config_name,
        "v1": v1,
        "v2": v2,
        "base_payload": create_payload,
    }

    subprocess.run(
        [vecu_cli_path, "vmconfig", "delete", config_name, "--version", v2],
        capture_output=True,
        text=True,
        check=False,
    )
    subprocess.run(
        [vecu_cli_path, "vmconfig", "delete", config_name, "--version", v1],
        capture_output=True,
        text=True,
        check=False,
    )



def pytest_generate_tests(metafunc):
    if "backend_url_configured" in metafunc.fixturenames:
        dev_url = os.environ.get("VECU_CLI_DEV_BACKEND_URL", "").strip()
        url_list = []
        ids = []
        if dev_url:
            url_list.append(dev_url)
            ids.append("dev")
        if not url_list:
            pytest.skip("VECU_CLI_DEV_BACKEND_URL environment variable not set")
        metafunc.parametrize("backend_url_configured", url_list, ids=ids, indirect=True, scope="module")


@pytest.fixture(scope="module")
def backend_url_configured(vecu_cli_path, request):
    url = request.param
    subprocess.run([vecu_cli_path, "config", "set-project", url], check=True)
    yield url
