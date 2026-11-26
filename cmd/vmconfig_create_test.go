/*
Copyright 2025 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestVmConfigCreateRunEArgumentValidation(t *testing.T) {
	err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "expected exactly one argument, got 0")

	err = vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"cfg1", "cfg2"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "expected exactly one argument, got 2")
}

func TestVmConfigCreateRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := vmConfigCreateCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmConfigCreateRunEInvalidFile(t *testing.T) {
	origFile := createVmConfigRequestFile
	origVersion := createVmConfigRequestVersion
	t.Cleanup(func() {
		createVmConfigRequestFile = origFile
		createVmConfigRequestVersion = origVersion
	})
	createVmConfigRequestFile = "/nonexistent/path/file.yaml"
	createVmConfigRequestVersion = "v1.0.0"

	err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"my-config"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to read VM config request file")
}

func TestVmConfigCreateRunEInvalidYAML(t *testing.T) {
	origFile := createVmConfigRequestFile
	origVersion := createVmConfigRequestVersion
	t.Cleanup(func() {
		createVmConfigRequestFile = origFile
		createVmConfigRequestVersion = origVersion
	})

	tmpFile := filepath.Join(t.TempDir(), "invalid.yaml")
	require.NoError(t, os.WriteFile(tmpFile, []byte("not: [valid: yaml:"), 0o644))
	createVmConfigRequestFile = tmpFile
	createVmConfigRequestVersion = "v1.0.0"

	err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"my-config"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to parse VM config request")
}

func TestVmConfigCreateRunENoConfig(t *testing.T) {
	origFile := createVmConfigRequestFile
	origVersion := createVmConfigRequestVersion
	t.Cleanup(func() {
		createVmConfigRequestFile = origFile
		createVmConfigRequestVersion = origVersion
	})

	tmpFile := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(tmpFile, []byte("{}"), 0o644))
	createVmConfigRequestFile = tmpFile
	createVmConfigRequestVersion = "v1.0.0"

	t.Setenv("HOME", t.TempDir())
	err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"my-config"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmConfigCreateRunEApiClientCreationError(t *testing.T) {
	origFile := createVmConfigRequestFile
	origVersion := createVmConfigRequestVersion
	t.Cleanup(func() {
		createVmConfigRequestFile = origFile
		createVmConfigRequestVersion = origVersion
	})

	tmpFile := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(tmpFile, []byte("{}"), 0o644))
	createVmConfigRequestFile = tmpFile
	createVmConfigRequestVersion = "v1.0.0"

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

	err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"my-config"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmConfigCreateRunECreateError(t *testing.T) {
	origFile := createVmConfigRequestFile
	origVersion := createVmConfigRequestVersion
	t.Cleanup(func() {
		createVmConfigRequestFile = origFile
		createVmConfigRequestVersion = origVersion
	})

	tmpFile := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(tmpFile, []byte("{}"), 0o644))
	createVmConfigRequestFile = tmpFile
	createVmConfigRequestVersion = "v1.0.0"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/my-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "create vm config failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"my-config"})
	require.EqualError(t, err, "create vm config failed")
}

func TestVmConfigCreateRunESuccess(t *testing.T) {
	origFile := createVmConfigRequestFile
	origVersion := createVmConfigRequestVersion
	t.Cleanup(func() {
		createVmConfigRequestFile = origFile
		createVmConfigRequestVersion = origVersion
	})

	tmpFile := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(tmpFile, []byte("{}"), 0o644))
	createVmConfigRequestFile = tmpFile
	createVmConfigRequestVersion = "v1.0.0"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/my-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "v1.0.0", r.URL.Query().Get("version"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "created"}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"my-config"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "CREATE VM configuration successful")
}

func TestVmConfigCreateRunEFromStdin(t *testing.T) {
	origFile := createVmConfigRequestFile
	origVersion := createVmConfigRequestVersion
	t.Cleanup(func() {
		createVmConfigRequestFile = origFile
		createVmConfigRequestVersion = origVersion
	})

	// Create a temp file and redirect stdin
	stdinFile := filepath.Join(t.TempDir(), "stdin.yaml")
	require.NoError(t, os.WriteFile(stdinFile, []byte("{}"), 0o644))
	f, err := os.Open(stdinFile)
	require.NoError(t, err)
	defer f.Close()

	originalStdin := os.Stdin
	os.Stdin = f
	t.Cleanup(func() { os.Stdin = originalStdin })

	createVmConfigRequestFile = "-"
	createVmConfigRequestVersion = "v1.0.0"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/my-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "created"}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"my-config"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "CREATE VM configuration successful")
}

func TestLoadVmConfigCreateRequestFileError(t *testing.T) {
	_, err := loadVmConfigCreateRequest("/nonexistent/path")
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to read VM config request file")
}

func TestReadVmConfigCreateRequestSourceStdinError(t *testing.T) {
	// Provide a closed file as stdin to trigger read error
	f, err := os.CreateTemp(t.TempDir(), "stdin")
	require.NoError(t, err)
	require.NoError(t, f.Close())

	originalStdin := os.Stdin
	closedFile, err := os.Open(f.Name())
	require.NoError(t, err)
	require.NoError(t, closedFile.Close()) // close it so reading fails

	os.Stdin = closedFile
	t.Cleanup(func() { os.Stdin = originalStdin })

	_, err = readVmConfigCreateRequestSource("-")
	require.Error(t, err)
}
