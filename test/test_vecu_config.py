import json
import subprocess
from pathlib import Path

import pytest

CONFIG_FILE = Path.home() / ".vecu" / "config.json"
KUBECONFIG_FILE = Path.home() / ".vecu" / "cache" / "kubeconfig.yaml"


def test_vecu_config_set_twice(vecu_cli_path, backend_url_configured):
    subprocess.run([vecu_cli_path, "config", "set-project", backend_url_configured], text=True, check=True)
    subprocess.run([vecu_cli_path, "config", "set-project", backend_url_configured], text=True, check=True)

    with CONFIG_FILE.open() as infile:
        config_file_content = json.load(infile)

    assert config_file_content['currentProject']['serverUrl'] == backend_url_configured
    subprocess.run(["kubectl", "get", "pods", "--kubeconfig", str(KUBECONFIG_FILE)], check=True)


@pytest.mark.parametrize("switch_direction", ["dev-to-qa"], indirect=False)
def test_vecu_config_switch_project(vecu_cli_path, switch_direction):
    """Verifies switching between dev and qa URLs. Only meaningful when both are set."""
    import os
    dev_url = os.environ.get("VECU_CLI_DEV_BACKEND_URL", "").strip()
    qa_url = os.environ.get("VECU_CLI_QA_BACKEND_URL", "").strip()
    if not dev_url or not qa_url:
        pytest.skip("Both VECU_CLI_DEV_BACKEND_URL and VECU_CLI_QA_BACKEND_URL must be set for project switch test")

    subprocess.run([vecu_cli_path, "config", "set-project", dev_url], text=True, check=True)
    subprocess.run([vecu_cli_path, "config", "set-project", qa_url], text=True, check=True)

    with CONFIG_FILE.open() as infile:
        config_file_content = json.load(infile)

    assert config_file_content['currentProject']['serverUrl'] == qa_url
    subprocess.run(["kubectl", "get", "pods", "--kubeconfig", str(KUBECONFIG_FILE)], check=True)

    # Switch back to dev so subsequent tests are not affected
    subprocess.run([vecu_cli_path, "config", "set-project", dev_url], text=True, check=True)
