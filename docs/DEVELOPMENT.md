# Development Guide

This document explains how to change, build, check, package, and release the
project.

## Build tools and commands

The project needs Go 1.25 or newer. Run `setup.sh` to install the extra tools
used by the build scripts. These Makefile commands are available:

| Command | What it does |
|--------|--------|
| `make build` | Builds a static binary at `bin/vecu` and adds the version |
| `make build-cross` | Builds Linux amd64/arm64 and Windows amd64 binaries, then creates ZIP files |
| `make check` | Runs `golangci-lint` with `CGO_ENABLED=0` |
| `make api` | Creates API code and mocks from the backend repository |
| `make api-mock` | Creates the mocks with `mockery` |
| `make package` | Builds packages for each supported platform under `distribution/` |
| `make install-linux` | Installs `bin/vecu` in `~/.local/bin` and adds Bash completion |
| `make deploy-staging` / `make deploy` | Publishes the platform packages |
| `make clean` | Removes binaries and package files |

`make api` clones the backend repository named by `BACKEND_GIT_URL` and
`BACKEND_GIT_TAG`. It then uses the five `api_cfg_*.yaml` files to generate the
API code. This command needs access to the backend repository, `oapi-codegen`,
and `mockery`.

## Adding a command

1. Create `cmd/<command>.go`, or use
   `cmd/<parent>_<subcommand>.go` for a subcommand.
2. Use `RunE` when the command can return an error.
3. Register the command with its parent in `init()`.
4. Add completion for values that can be looked up dynamically.
5. Add tests in `cmd/<command>_test.go`.

Return errors from commands instead of calling an exit function inside them.
Use the existing completion helpers for configuration names, versions, and
partitions.

## Adding an API endpoint

1. Update the OpenAPI specification in the backend repository.
2. Run `make api` to create the new API types.
3. Add a `.Result()` method in `internal/api/response_extension.go`.
4. Add the client method in the matching
   `internal/apiclient/apiclient_<domain>.go` file.
5. Run `make api-mock` to update the mocks.
6. Add tests.

Do not edit generated files by hand. Put CLI-specific behavior in
`internal/api/response_extension.go`, `request_extension.go`, or the matching
`internal/apiclient` file.

## Modifying authentication

- Login and token logic is in `internal/authclient/`.
- Token files are managed by `internal/config/cache.go`.
- API authentication is set up in `internal/apiclient/apiclient.go`.

When changing authentication, test both Keycloak login and certificate-based
connections when the changed code supports both.

## Versions and releases

The Makefile writes the client version into `cmd.version` when it builds:

- An exact Git tag becomes the version without a leading `v`.
- A build without a Git tag becomes `unreleased-<short-sha>`.

The package scripts are in `distribution/vhpc-tools_{platform}`. The deploy
scripts need the organization's Artifactory credentials in `~/.netrc`.

To create and publish a release:

1. Run `make package`.
2. Test the package in the matching
   `distribution/vhpc-tools_{platform}/vecu-tools` directory.
3. Publish it with `make deploy-staging` or `make deploy`.

## Debugging and review

Add `-v` to show debug logs:

```bash
vecu -v <command>
```

The logs include HTTP requests, state changes, and other internal steps.

Before submitting a change, run the relevant tests and `make check`. If an API
specification or generated interface changed, also run the required generation
command.
