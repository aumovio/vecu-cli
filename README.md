# vECU CLI

`vecu` is a command-line tool for managing **virtual ECUs** (Electronic Control
Units) on the vECU Creator cloud platform. It lets you create, configure, run, and
connect to vECUs and virtual machines (VMs) from your terminal, talking to a
REST backend and, for lower-level operations, directly to Kubernetes.

Virtual ECUs (vECUs) emulate the behavior of physical automotive ECUs. Running
them in the cloud lets teams develop and test ECU software without physical
hardware. The vecu CLI is the entry point for that workflow: provisioning
environments, managing their lifecycle, and opening interactive sessions into
them.

## Features

- **vECU lifecycle** — create, list, start, stop, schedule, and delete vECUs.
- **VM management** — create and manage VMs, generate RDP connections, protect
  and refresh instances.
- **Configuration management** — upload, download, and manage vECU/VM
  configuration schemas and resource quotas.
- **Partition access** — exec an interactive shell into a partition pod and
  stream its logs (via Kubernetes).
- **Secrets** — create, update, list, and delete secrets.
- **Authentication** — OAuth2 device flow via Keycloak, or certificate-based auth,
  with automatic token caching and refresh.
- **DevSpace integration** — scaffold and launch containerized dev environments.
- **Shell completion** — dynamic tab-completion for config names, versions, and
  partitions.

## How It Works

The CLI communicates with three systems:

```
┌─────────────┐     HTTPS       ┌──────────────────────┐
│  vecu CLI   │ ──────────────► │  vECU Creator        │
│             │                 │  Backend API         │
└──────┬──────┘                 └──────────────────────┘
       │
        │  Kubernetes API       ┌──────────────────────┐
       ├───────────────────────►│  Kubernetes Cluster  │
       │                        │  (vECU Pods)         │
       │                        └──────────────────────┘
       │  OAuth2 Device Flow    ┌──────────────────────┐
       └───────────────────────►│  Keycloak            │
                                │  (Identity Provider) │
```

- **Backend API** (HTTPS) — all vECU/VM lifecycle and configuration operations.
- **Kubernetes** — partition-level operations such as exec and log streaming.
- **Keycloak** — user authentication via the OAuth2 device flow.

API types are generated from the backend's OpenAPI specifications, which are
kept in [oapi_config/](oapi_config/). The generated `internal/api/*.gen.go` files
are not committed; `make build` generates them. See
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the implementation flows and
local state details.

## Requirements

- **Go 1.25+** (to build from source)
- **GNU Make** (for the Makefile targets on Linux and macOS)
- Access to the target Kubernetes cluster for partition operations and DevSpace
- Network access to your vECU Creator backend and, for OAuth2 deployments, its Keycloak endpoint
- Access to a vECU Creator project and its project API URL

For certificate-authenticated vECU Creator deployments, also provide the client
certificate files expected by the CLI:

```text
~/.ccp/client.bundle.pem
~/.ccp/client.key.pem
```

## Setup, Build, and Installation


### Linux and macOS:

```bash
# Install the small set of helper tools used by the build scripts
./setup.sh

# Download Go module dependencies
go mod download

# Generate the API client code from oapi_config/ and build a static binary to bin/vecu
make build

# Verify
./bin/vecu -h
```

On Linux you can install the binary and bash completion in one step:

```bash
make install-linux
```

### Windows PowerShell:

```powershell
# Prepare dependencies, generate the API client code and build the executable
New-Item -ItemType Directory -Force .\bin | Out-Null
go mod download
$OapiCodegen = "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.5.0"
go run $OapiCodegen -config api_cfg_state.yaml oapi_config/state.yaml
go run $OapiCodegen -config api_cfg_vecu_schema.yaml oapi_config/vecu-schema.yaml
go run $OapiCodegen -config api_cfg_vm_schema.yaml oapi_config/vm-schema.yaml
go run $OapiCodegen -config api_cfg_main.yaml oapi_config/vecu-creator-api.yaml
go run $OapiCodegen -config api_cfg_config_schema.yaml oapi_config/config-schema.yaml
go build -o .\bin\vecu.exe .
.\bin\vecu.exe -h
```

To install the executable for your Windows user, copy it to a directory in
your user `PATH`:

```powershell
$InstallDir = Join-Path $HOME "bin"
New-Item -ItemType Directory -Force $InstallDir | Out-Null
Copy-Item .\bin\vecu.exe (Join-Path $InstallDir "vecu.exe") -Force

$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (($UserPath -split ';') -notcontains $InstallDir) {
  [Environment]::SetEnvironmentVariable("Path", "$InstallDir;$UserPath", "User")
}
```

Open a new PowerShell window so it receives the updated `PATH`, then verify the
installation:

```powershell
vecu.exe -h
```

The Linux-only `make install-linux` target is not required on Windows. You can
run the installed `vecu.exe` directly from PowerShell. The CLI uses Kubernetes
libraries directly for partition operations; the external `kubectl.exe` is only
needed for workflows or tests that explicitly call it.

`setup.sh` installs `cobra-cli` and `gox`. `oapi-codegen` does not need to be
installed; the Makefile runs a pinned version through `go run`. `make api-mock`
and `make api` require `mockery`, and `make check` requires `golangci-lint`.

| Target | Purpose |
|--------|---------|
| `make api-codegen` | Generates `internal/api/*.gen.go` from the specs in `oapi_config/`. Run automatically by `make build`, `make build-cross` and `make package` |
| `make api-mock` | Regenerates the mocks in `mocks/api/` |
| `make api` | Runs `api-codegen` and `api-mock` |
| `make check` | Runs `api-codegen`, then `golangci-lint` |

### Updating the API specifications

Whenever the specs in `oapi_config/` change:

1. Replace the relevant files in `oapi_config/` with the new backend specifications.
2. Run `make api` to regenerate the API code and the mocks (requires mockery
   v2.53.7 or later; v2.53.5 does not work with Go 1.25).
3. Commit the updated `oapi_config/` files together with the regenerated
   `mocks/api/mock.gen.go`. Without the regenerated mock, lint and unit tests fail
   to compile when the API interface changes.

## Getting Started

The project URL is shown in the vECU Creator UI Quickstart guide. It must use this
shape, including the project ID and `/api` suffix:

```text
https://<domain>/<project-id>/api
```

Set the project before running any command that calls the backend. This command
checks the endpoint, discovers the deployment's authentication method, stores
the project as current, and prepares the cached Kubernetes configuration.

The following examples assume the CLI is installed and available as `vecu`.
When running directly from the build directory, replace `vecu` with `./bin/vecu`.

```bash
# 1. Configure the project
vecu config set-project https://<domain>/<project-id>/api

# 2. Authenticate for OAuth2/Keycloak deployments
vecu auth login

# 3. Create a vECU from a released configuration
vecu create my-vecu --config ad_cockpit_hpc --version 1.0.0

# 4. Inspect and control it
vecu list
vecu start my-vecu
vecu stop my-vecu
vecu delete my-vecu
```

For a headless machine, use `--no-browser` with `config set-project` and/or
`auth login`; follow the displayed device-flow instructions. CI jobs should use
`--non-interactive` with `config set-project` and provide credentials through the
deployment's supported authentication mechanism.

Certificate-authenticated deployments do not use `auth login`; the CLI uses the
certificate files listed in [Requirements](#requirements). Configuration and
cached credentials are stored under `~/.vecu/`. Add `-v` to any command for
verbose debug logging.

To inspect the selected project and local configuration:

```bash
./bin/vecu config view
./bin/vecu version --client
```

For partition operations, ensure `kubectl` can reach the target cluster after
the project has been configured. The CLI maintains its generated kubeconfig in
`~/.vecu/cache/kubeconfig.yaml`.

## Command Overview

| Command group | Purpose |
|---------------|---------|
| `vecu config` | Set and view the active project |
| `vecu auth` | Log in and retrieve access tokens |
| `vecu create` / `delete` / `list` | Manage vECUs |
| `vecu start` / `stop` / `schedule` | Control the vECU lifecycle |
| `vecu partition` | Exec into and stream logs from partition pods |
| `vecu secret` | Manage secrets |
| `vecu vecuconfig` | Manage vECU configurations and quotas |
| `vecu vm` | Manage VMs (create, RDP, protect, refresh, etc.) |
| `vecu vmconfig` | Manage VM configurations |
| `vecu devspace` | Scaffold and launch dev environments |
| `vecu version` | Show CLI and backend version |

Run `vecu <command> -h` for full flags and subcommands.

## Building and testing

Build and release commands are documented in
[DEVELOPMENT.md](docs/DEVELOPMENT.md). Detailed Windows, DevSpace, container,
and Python test instructions are in [LOCAL-TESTING.md](docs/LOCAL-TESTING.md).

For a quick local test run, first generate the API code (`make api-codegen`), then:

```bash
go test ./...
```

## Tech Stack

Built in Go with [Cobra](https://github.com/spf13/cobra) for the command
framework and [Viper](https://github.com/spf13/viper) for configuration. API
clients are generated with [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)
and mocks with [mockery](https://github.com/vektra/mockery). Kubernetes access uses
the official `client-go` libraries.

## Contributing

Contributions are welcome. Before opening a pull request:

1. Follow the conventions in [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) for adding
   commands or API endpoints.
2. Run `make check` and `go test ./...` and ensure both pass.
3. If you change the specs in `oapi_config/`, follow
   [Updating the API specifications](#updating-the-api-specifications).

## Documentation

- [Architecture](docs/ARCHITECTURE.md) — how the CLI is structured and how its
  main operations work.
- [Development Guide](docs/DEVELOPMENT.md) — how to change, generate, package,
  and release the project.
- [Testing Guide](docs/LOCAL-TESTING.md) — detailed local, DevSpace, and Python
  test instructions.
