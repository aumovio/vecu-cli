import logging
import subprocess
from pathlib import Path

import pytest
import yaml

logger = logging.getLogger(__name__)

@pytest.fixture(scope="session")
def vecu_name_aux_nonandroid(vecu_name):
    vecu_name_aux_nonandroid = vecu_name + "-aux"
    max_length = 25
    if len(vecu_name_aux_nonandroid) >= max_length:
        vecu_name_aux_nonandroid = vecu_name_aux_nonandroid[-max_length:]
    if vecu_name_aux_nonandroid.startswith("-"):
        vecu_name_aux_nonandroid = vecu_name_aux_nonandroid[1:]
    yield vecu_name_aux_nonandroid


@pytest.fixture(scope="session")
def devcontainer_nonandroid():
    yield "dev_linux_ad_cockpit_hpc"


@pytest.fixture(scope="session")
def vecu_name_aux_android(vecu_name):
    vecu_name_aux_android = vecu_name + "-aux-android"
    max_length = 25
    if len(vecu_name_aux_android) >= max_length:
        vecu_name_aux_android = vecu_name_aux_android[-max_length:]
    if vecu_name_aux_android.startswith("-"):
        vecu_name_aux_android = vecu_name_aux_android[1:]
    yield vecu_name_aux_android


@pytest.fixture(scope="session")
def devcontainer_android():
    yield "dev_android_ad_cockpit_hpc"

def test_vecucli_01_create_vecuaux_nonandroid(vecu_cli_path, vecu_name_aux_nonandroid, devcontainer_nonandroid, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "create", vecu_name_aux_nonandroid, "--config", devcontainer_nonandroid], capture_output=True, text=True, check=True)
    logger.info(result.stdout)


def test_vecucli_02_create_vecuaux_android(vecu_cli_path, vecu_name_aux_android, devcontainer_android, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "create", vecu_name_aux_android, "--config", devcontainer_android], capture_output=True, text=True, check=True)
    logger.info(result.stdout)


def test_vecucli_03_devspace_init_devcontainer_vecuconfig_nonandroid_valid_yaml(vecu_cli_path, devcontainer_nonandroid, tmp_path, backend_url_configured):
    subprocess.run([vecu_cli_path, "devspace", "init", "devcontainer", devcontainer_nonandroid], capture_output=True, text=True, check=True, cwd=tmp_path)
    devspace_file = tmp_path / 'devspace.yaml'
    assert devspace_file.exists()

    yaml_data = yaml.safe_load(devspace_file.read_text())
    logger.info(yaml_data)

    pipelines = yaml_data.get("pipelines", {})
    dev_pipeline = pipelines.get("dev", "")
    ci_pipeline = pipelines.get("ci", "")

    assert devcontainer_nonandroid in dev_pipeline, f"'{devcontainer_nonandroid}' not found in dev pipeline"
    assert devcontainer_nonandroid in ci_pipeline, f"'{devcontainer_nonandroid} 'not found in ci pipeline"


def test_vecucli_04_devspace_init_devcontainer_vecuconfig_android_valid_yaml(vecu_cli_path, devcontainer_android, tmp_path, backend_url_configured):
    subprocess.run([vecu_cli_path, "devspace", "init", "devcontainer", devcontainer_android], capture_output=True, text=True, check=True, cwd=tmp_path)
    devspace_file = tmp_path / 'devspace.yaml'
    assert devspace_file.exists()

    yaml_data = yaml.safe_load(devspace_file.read_text())
    logger.info(yaml_data)

    pipelines = yaml_data.get("pipelines", {})
    dev_pipeline = pipelines.get("dev", "")
    ci_pipeline = pipelines.get("ci", "")

    assert devcontainer_android in dev_pipeline, f"'{devcontainer_android}' not found in dev pipeline"
    assert devcontainer_android in ci_pipeline, f"'{devcontainer_android}' not found in ci pipeline"


def test_vecucli_05_devspace_init_devcontainer_vecuaux_nonandroid_valid_yaml(vecu_cli_path, vecu_name_aux_nonandroid, devcontainer_nonandroid, tmp_path, backend_url_configured):
    subprocess.run([vecu_cli_path, "devspace", "init", "devcontainer", "--vecu", vecu_name_aux_nonandroid], capture_output=True, text=True, check=True, cwd=tmp_path)
    devspace_file = tmp_path / 'devspace.yaml'
    assert devspace_file.exists()

    yaml_data = yaml.safe_load(devspace_file.read_text())
    logger.info(yaml_data)

    pipelines = yaml_data.get("pipelines", {})
    dev_pipeline = pipelines.get("dev", "")
    ci_pipeline = pipelines.get("ci", "")

    assert devcontainer_nonandroid in dev_pipeline, f"'{devcontainer_nonandroid}' not found in dev pipeline"
    assert devcontainer_nonandroid in ci_pipeline, f"'{devcontainer_nonandroid} 'not found in ci pipeline"


def test_vecucli_06_devspace_init_devcontainer_vecuaux_android_valid_yaml(vecu_cli_path, vecu_name_aux_android, devcontainer_android, tmp_path, backend_url_configured):
    subprocess.run([vecu_cli_path, "devspace", "init", "devcontainer", "--vecu", vecu_name_aux_android], capture_output=True, text=True, check=True, cwd=tmp_path)
    devspace_file = tmp_path / 'devspace.yaml'
    assert devspace_file.exists()

    yaml_data = yaml.safe_load(devspace_file.read_text())
    logger.info(yaml_data)

    pipelines = yaml_data.get("pipelines", {})
    dev_pipeline = pipelines.get("dev", "")
    ci_pipeline = pipelines.get("ci", "")

    assert devcontainer_android in dev_pipeline, f"'{devcontainer_android}' not found in dev pipeline"
    assert devcontainer_android in ci_pipeline, f"'{devcontainer_android}' not found in ci pipeline"


def test_vecucli_07_devspace_init_devcontainer_invalid_usage(vecu_cli_path, vecu_name_aux_nonandroid, devcontainer_nonandroid, backend_url_configured):
    res = subprocess.run([vecu_cli_path, "devspace", "init", "devcontainer", vecu_name_aux_nonandroid, "--vecu", devcontainer_nonandroid], check=False)
    assert res.returncode != 0


def test_vecucli_08_delete_vecuaux_nonandroid(vecu_cli_path, vecu_name_aux_nonandroid, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "delete", vecu_name_aux_nonandroid], capture_output=True, text=True, check=True)
    logger.info(result.stdout)


def test_vecucli_09_delete_vecuaux_android(vecu_cli_path, vecu_name_aux_android, backend_url_configured):
    result = subprocess.run([vecu_cli_path, "delete", vecu_name_aux_android], capture_output=True, text=True, check=True)
    logger.info(result.stdout)

