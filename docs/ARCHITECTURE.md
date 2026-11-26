# How the CLI Works

This document explains how the CLI is built and what happens when a command
runs.

## Main parts

```
main.go
  └── cmd.Execute()
        └── Cobra root command and registered subcommands
              ├── internal/config       project settings and cached files
              ├── internal/apiclient    calls the backend REST API
              │     ├── internal/api    generated API types and client
              │     └── internal/authclient (Keycloak login and tokens)
              ├── internal/kubernetes   talks directly to the Kubernetes API
              └── helper packages       paths, formatting, and tab completion
```

`main.go` only calls `cmd.Execute()`. Each command registers itself in an
`init` function. Before a command runs, `cmd/root.go` sets up logging and the
global verbose flag.

## Source-code architecture

The main source-code dependencies are arranged like this:

```text
main.go
  |
  v
cmd/ ---------------------- Cobra commands and user input
  |
  +--> internal/config/ ---- project settings and local cache
  |
  +--> internal/apiclient/ - backend API calls
  |          |
  |          +--> internal/api/ -------- generated API types and client
  |          |          |
  |          |          +--------------> Backend REST API
  |          |
  |          +--> internal/authclient/ - Keycloak login and token refresh
  |
  +--> internal/kubernetes/ - pod, log, and exec calls through client-go
             |
             +--------------> Kubernetes API and vECU pods

cmd/devspace_dev.go --------> external vecu-devspace program

internal/config/ -----------> ~/.vecu/config.json and cache/
```

The command layer coordinates the work but does not implement the backend or
Kubernetes protocols. `internal/apiclient/` owns backend requests,
`internal/api/` contains generated API code, and `internal/kubernetes/` owns
direct Kubernetes access. The configuration and filesystem packages provide
shared local state to these layers.

The CLI uses two separate connections. It uses the generated client in
`internal/api` for backend REST requests. It uses `k8s.io/client-go` directly
for finding pods, reading logs, and running commands in pods. It does not run
the external `kubectl` program for these operations. The DevSpace command is
different: `cmd/devspace_dev.go` starts the external `vecu-devspace` program.

## How authentication starts

`internal/apiclient/apiclient.go:New` first looks for authentication information
in the `auth_info` cache. If it is not there, it asks the backend for it and
saves the result. It then chooses one of two ways to connect:

- Keycloak: `GetAuthClientUsingServiceInfo` creates an `AuthClient`. The client
  gets a token, checks whether it is still valid, refreshes it when needed, and
  adds the `Authentication` and `Project-Id` headers to backend requests.
- Client certificates: `newWithCertificatesAuth` loads the certificate files
  and checks the backend with a health-check request.

`internal/authclient/authclient.go` stores tokens by Keycloak URL in
`~/.vecu/cache/backend_token`. If no token exists, it returns
`ErrVecuLoginRequired`. An expired access token is refreshed. An expired refresh
token requires a new login. Login asks Keycloak for a device code, shows the
verification URL, optionally opens a browser, and waits for the login to finish.

## What happens during common operations

### Selecting a project

1. `cmd/config_setproject.go:configSetProjectCmd` gets service information and
   checks that the backend is healthy.
2. It saves the project URL and updates the `auth_info` cache through
   `apiclient.UpdateAuthInfoInCache`.
3. `kubernetes.GenerateKubeConfig` asks the backend for the cluster URL,
   certificate authority data, namespace, and cluster name.
4. It writes a Kubernetes configuration to
   `~/.vecu/cache/kubeconfig.yaml`. That file tells Kubernetes to get a token by
   running `vecu auth get-token`.
5. The old Kubernetes token is removed so the next request uses the new project.

### Creating a vECU

1. `cmd/create.go:createCmd.RunE` finds the current project and creates an API
   client with `apiclient.New`.
2. It builds a request from `--config`, `--version`, and `--partitions`, or
   reads a YAML file supplied with `--from-file`.
3. `ApiClient.CreateVecu` sends the request. Unless `--no-wait` is used,
   `PollForVecuState` checks the vECU until its state becomes `ACTIVE`.

### Running a command in a partition

1. `cmd/partition_exec.go` gets the vECU ID through the backend API.
2. `kubernetes.GetPod` uses `client-go` to find a pod with matching `vecuId` and
   `partitionName` labels. It requires exactly one matching pod.
3. `kubernetes.Exec` creates the Kubernetes exec request and uses
   `remotecommand.NewSPDYExecutor` to run it.
4. In normal mode, the command output is collected and printed. In interactive
   mode, terminal input and output are streamed directly.

`kubernetes.GetPodLogs` uses the same client and streams pod logs to the
terminal. It also does not start `kubectl`.

## Files saved on the local machine

`internal/config/cache.go` saves and loads JSON files. It writes the Kubernetes
configuration with `clientcmd.WriteToFile`.

| Path | Owner | Contents | Refresh or invalidation |
|------|-------|----------|-------------------------|
| `~/.vecu/config.json` | `internal/config` | Projects and current project | Updated by config commands |
| `~/.vecu/cache/auth_info` | `internal/apiclient` | Service info keyed by server URL | Replaced when service info is fetched |
| `~/.vecu/cache/backend_token` | `internal/authclient` | OAuth tokens keyed by Keycloak URL | Updated on login/refresh; removed if corrupt |
| `~/.vecu/cache/exec_credential` | `internal/kubernetes` | Kubernetes exec credential | Reused before expiry buffer; invalidated on project change |
| `~/.vecu/cache/kubeconfig.yaml` | `internal/kubernetes` | Cluster, namespace, CA, and exec auth | Regenerated when missing or outdated |

## Errors and long-running work

Known local problems use named errors such as `config.ErrNotConfigured`,
`config.ErrCacheMiss`, and `authclient.ErrVecuLoginRequired`. The `.Result()`
methods in `internal/api/response_extension.go` turn API responses into Go
values or errors. Command errors go back through Cobra, and `cmd.Execute` exits
with status 1.

Long operations run in the foreground. Creating a vECU repeatedly checks the
backend until the requested state is reached. Device login checks the token
endpoint at the interval returned by Keycloak. Kubernetes exec and log commands
stay open while their remote stream is active. Interactive exec also watches
terminal size and restores the terminal when it ends.

## Generated files

Files matching `internal/api/*.gen.go` and generated mocks are created by tools;
do not edit them by hand. `make api` clones the backend repository at the tag
in the Makefile, runs `oapi-codegen` with the `api_cfg_*.yaml` files, and then
runs `mockery`. `make api-mock` only regenerates the mocks. The hand-written API
response and request extensions stay next to the generated files.
