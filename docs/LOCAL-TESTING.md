# Testing Guide

This document contains detailed ways to run the tests. 

## Run tests on Windows

For general installation requirements, see the root `README.md`. To run tests
directly on Windows, you need:

- Go 1.25+ installed and in `PATH`
- Git Bash or PowerShell

Run the commands from the repository root.

```bash
go test ./...
```

Run only selected packages or tests when you are working on one area:

```bash
go test ./internal/apiclient/...
go test ./cmd/...
go test ./internal/authclient/...
go test ./internal/config/...

go test -run TestMyFunction ./cmd/...
go test -run TestCreate ./cmd/...
go test -run TestCreate/success_case ./cmd/...
```

Use these options for more information, coverage, or race detection:

```bash
go test -v ./...
go test -cover ./...
go test -race ./...
```

To create an HTML coverage report:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

If tests fail because of CGO, run them with CGO disabled:

```bash
CGO_ENABLED=0 go test ./...
```

## Run tests in DevSpace

This runs tests inside the Linux container defined in `devspace.yaml`. Use it
when the Windows toolchain is not enough or when testing Kubernetes-related
code.

Prerequisites:

- `devspace` CLI installed on Windows
- `kubectl` configured with access to the cluster
- A configured `vecu` CLI project
- `~/.netrc` with Artifactory credentials
- `~/.ssh/` with SSH keys
- `~/.kube/` with kubeconfig

Start the environment from the repository root:

```bash
devspace dev
```

The pipeline starts a `go-build:0.50` container, copies the repository to
`/workspace/vecu-cli`, and opens a remote workspace. Connect with the SSH alias
created from `VHPC_NAME`:

```bash
ssh ${USERNAME}-vecu-cli.caedge
```

Inside the container, run the tests:

```bash
cd /workspace/vecu-cli
go test ./...
go test -v ./internal/apiclient/...
go test -run TestCreateVecu ./cmd/...
go test -cover ./...
```

Stop DevSpace from the local terminal:

```bash
devspace purge
```

## Run tests in a local dev container

For a local container without Kubernetes, use Docker Desktop and the VS Code
Dev Containers extension. Reopen the repository in the detected container, then
run:

```bash
go test ./...
go test -run TestMyFunction ./cmd/...
```

The container also makes local SSH, Artifactory, Kubernetes, and vECU
configuration directories available to the tests.

## Run Python integration tests

The Python tests in `test/` run the CLI against a running backend.

Prerequisites:

- Python 3.13+
- Poetry
- Access to the vECU Creator test environment
- `~/.netrc` with Artifactory credentials for private PyPI packages

Install the Python dependencies and run the tests with:

```bash
cd test
poetry install
poetry run pytest
poetry run pytest test_vecu_cli.py
poetry run pytest test_vecu_cli.py::test_create_vecu
poetry run pytest -v
```

## Troubleshooting

### Go cannot find a package

From the repository root, run `go mod download`.

### Tests fail because of CGO

Run the tests with `CGO_ENABLED=0`, as shown above.

### DevSpace does not sync files

Check the exclude list in `devspace.yaml`, especially `bin/` and distribution
files. Run `devspace sync` to sync the files again.

### Mocks are out of date

After changing an API interface, regenerate the mocks:

```bash
make api-mock
```

### Permission denied in the DevSpace container

The container runs as user 1000. Fix the workspace ownership with:

```bash
sudo chown -R 1000:1000 /workspace
```
