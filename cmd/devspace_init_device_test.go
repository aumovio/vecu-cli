/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestInitDeviceValidArgsFunctionWithAlreadyProvidedArg(t *testing.T) {
	completions, directive := initDeviceCmd.ValidArgsFunction(initDeviceCmd, []string{"already"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestInitDeviceValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := initDeviceCmd.ValidArgsFunction(initDeviceCmd, []string{}, "cfg")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestInitDeviceVecuFlagCompletion(t *testing.T) {
	completion, ok := initDeviceCmd.GetFlagCompletionFunc("vecu")
	require.True(t, ok)

	t.Setenv("HOME", t.TempDir())
	completions, directive := completion(initDeviceCmd, []string{}, "vec")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestInitDeviceRunEExistingDevspaceFile(t *testing.T) {
	withCwd(t, t.TempDir())
	require.NoError(t, os.WriteFile("devspace.yaml", []byte("already exists\n"), 0o644))

	err := initDeviceCmd.RunE(&cobra.Command{}, []string{"cfg"})
	require.EqualError(t, err, "devspace.yaml file already exists")
}

func TestInitDeviceRunENoConfig(t *testing.T) {
	withCwd(t, t.TempDir())
	t.Setenv("HOME", t.TempDir())

	err := initDeviceCmd.RunE(&cobra.Command{}, []string{"cfg"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestInitDeviceRunENeitherConfigNorVecu(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	err := initDeviceCmd.RunE(&cobra.Command{}, []string{})
	require.EqualError(t, err, "either provide a single positional argument representing vecuConfig, or use the --vecu flag to specify a vECU name — but not both")
}

func TestInitDeviceRunEPositionalArgWithVecuFlag(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	err := initDeviceCmd.RunE(cmd, []string{"cfg"})
	require.EqualError(t, err, "the --vecu flag is not supported when a positional argument (representing vecuConfig) is provided")
}

func TestInitDeviceRunEApiClientCreationError(t *testing.T) {
	withCwd(t, t.TempDir())
	t.Setenv("HOME", t.TempDir())

	serverURL := "http://127.0.0.1/project/api"
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject(serverURL)}))

	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache(serverURL, &api.ServiceInfoResponse{
		AuthType:    &authType,
		CliClientId: &clientID,
		KeycloakUrl: &emptyKeycloak,
		Scope:       &scope,
	}))

	err := initDeviceCmd.RunE(&cobra.Command{}, []string{"cfg"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestInitDeviceRunEGetLatestVersionError(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "list failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := initDeviceCmd.RunE(&cobra.Command{}, []string{"cfg"})
	require.EqualError(t, err, "list failed")
}

func TestInitDeviceRunEGetConfigFileError(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"configName": "cfg", "versions": []map[string]any{{"version": "1.0.0"}}},
		}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "config fetch failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := initDeviceCmd.RunE(&cobra.Command{}, []string{"cfg"})
	require.EqualError(t, err, "config fetch failed")
}

func TestInitDeviceRunEGetPartitionsFromConfigError(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"configName": "cfg", "versions": []map[string]any{{"version": "1.0.0"}}},
		}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("partitions: ["))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	err := initDeviceCmd.RunE(&cobra.Command{}, []string{"cfg"})
	require.Error(t, err)
}

func TestInitDeviceRunEGetVecuPartitionsError(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalVecu := vecu
	t.Cleanup(func() {
		vecu = originalVecu
	})
	vecu = "my-vecu"

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/my-vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vecu not found"}))
	})
	startVecuAPI8443Server(t, mux)

	err := initDeviceCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "vecu not found")
}

func TestInitDeviceRunEPositionalConfigSuccessCreatesFile(t *testing.T) {
	workDir := filepath.Join(t.TempDir(), "verylongfoldername123")
	require.NoError(t, os.MkdirAll(workDir, 0o755))
	withCwd(t, workDir)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"configName": "cfg", "versions": []map[string]any{{"version": "1.0.0"}, {"version": "1.2.0"}}},
		}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("partitions:\n  - partitionName: linux\n    partitionType: licoos\n"))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	err := initDeviceCmd.RunE(&cobra.Command{}, []string{"cfg"})
	require.NoError(t, err)

	out, err := os.ReadFile("devspace.yaml")
	require.NoError(t, err)
	require.Contains(t, string(out), "partitionName: linux")
	require.Contains(t, string(out), "partitionName: bastion")
	require.Contains(t, string(out), "vecu-${AUX_NAME}.linux")
}

func TestInitDeviceRunEVecuFlagSuccessCreatesFile(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalVecu := vecu
	t.Cleanup(func() {
		vecu = originalVecu
	})
	vecu = "my-vecu"

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/my-vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "my-vecu",
			"vecuId":      "id-1",
			"devicePartitions": []map[string]any{
				{"partitionName": "android", "partitionType": "android"},
				{"partitionName": "bastion", "partitionType": "bastion"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := initDeviceCmd.RunE(cmd, []string{})
	require.NoError(t, err)

	out, err := os.ReadFile("devspace.yaml")
	require.NoError(t, err)
	require.Contains(t, string(out), "partitionName: android")
	require.Contains(t, string(out), "partitionType: android")
}

func TestInitDeviceRunEGetwdError(t *testing.T) {
	base := t.TempDir()
	workDir := filepath.Join(base, "work")
	require.NoError(t, os.MkdirAll(workDir, 0o755))
	withCwd(t, workDir)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalVecu := vecu
	t.Cleanup(func() {
		vecu = originalVecu
	})
	vecu = "my-vecu"

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/my-vecu", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "my-vecu",
			"vecuId":      "id-1",
			"devicePartitions": []map[string]any{
				{"partitionName": "linux", "partitionType": "licoos"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	require.NoError(t, os.RemoveAll(workDir))
	err := initDeviceCmd.RunE(cmd, []string{})
	require.Error(t, err)
}

func TestInitDeviceRunETemplateParseError(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalTemplate := templateDataDirectDeviceConnection
	t.Cleanup(func() {
		templateDataDirectDeviceConnection = originalTemplate
	})
	templateDataDirectDeviceConnection = "{{"

	originalVecu := vecu
	t.Cleanup(func() {
		vecu = originalVecu
	})
	vecu = "my-vecu"

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/my-vecu", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "my-vecu",
			"vecuId":      "id-1",
			"devicePartitions": []map[string]any{
				{"partitionName": "linux", "partitionType": "licoos"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := initDeviceCmd.RunE(cmd, []string{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "template")
}

func TestInitDeviceRunECreateFileError(t *testing.T) {
	workDir := t.TempDir()
	withCwd(t, workDir)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalVecu := vecu
	t.Cleanup(func() {
		vecu = originalVecu
	})
	vecu = "my-vecu"

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/my-vecu", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "my-vecu",
			"vecuId":      "id-1",
			"devicePartitions": []map[string]any{
				{"partitionName": "linux", "partitionType": "licoos"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	require.NoError(t, os.Chmod(workDir, 0o555))
	t.Cleanup(func() {
		_ = os.Chmod(workDir, 0o755)
	})

	err := initDeviceCmd.RunE(cmd, []string{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "error creating file")
}

func TestInitDeviceRunETemplateExecuteError(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalTemplate := templateDataDirectDeviceConnection
	t.Cleanup(func() {
		templateDataDirectDeviceConnection = originalTemplate
	})
	templateDataDirectDeviceConnection = "{{index .Partitions 10}}"

	originalVecu := vecu
	t.Cleanup(func() {
		vecu = originalVecu
	})
	vecu = "my-vecu"

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/my-vecu", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "my-vecu",
			"vecuId":      "id-1",
			"devicePartitions": []map[string]any{
				{"partitionName": "linux", "partitionType": "licoos"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := initDeviceCmd.RunE(cmd, []string{})
	require.Error(t, err)
	require.Contains(t, strings.ToLower(err.Error()), "error executing template")
}

func TestInitDeviceRunEFailedToGetPartitionsBranchIsUnreachable(t *testing.T) {
	withCwd(t, t.TempDir())
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	err := initDeviceCmd.RunE(&cobra.Command{}, []string{})
	require.EqualError(t, err, "either provide a single positional argument representing vecuConfig, or use the --vecu flag to specify a vECU name — but not both")
}

func withCwd(t *testing.T, dir string) {
	t.Helper()

	oldWd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
	})
}
