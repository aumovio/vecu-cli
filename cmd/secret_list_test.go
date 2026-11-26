/*
Copyright 2025 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestSecretListRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := secretListCmd.RunE(cmd, []string{"unexpected"})
	require.EqualError(t, err, "usage failed")
}

func TestSecretListRunEApiClientCreationError(t *testing.T) {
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

	err := secretListCmd.RunE(secretListCmd, []string{})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestSecretListRunESuccessTable(t *testing.T) {
	origFormat := secretListOutputFormat
	t.Cleanup(func() { secretListOutputFormat = origFormat })
	secretListOutputFormat = "table"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	now := time.Now().UTC()
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"secretName": "my-registry", "createdAt": now.Format(time.RFC3339)},
			{"secretName": "another-registry", "createdAt": now.Format(time.RFC3339)},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := secretListCmd.RunE(secretListCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "my-registry")
	require.Contains(t, output, "another-registry")
}

func TestSecretListRunESuccessJSON(t *testing.T) {
	origFormat := secretListOutputFormat
	t.Cleanup(func() { secretListOutputFormat = origFormat })
	secretListOutputFormat = "json"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"secretName": "my-registry"},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := secretListCmd.RunE(secretListCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "my-registry")
}

func TestSecretListRunEUnsupportedFormat(t *testing.T) {
	origFormat := secretListOutputFormat
	t.Cleanup(func() { secretListOutputFormat = origFormat })
	secretListOutputFormat = "yaml"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{}))
	})
	startVecuAPI8443Server(t, mux)

	err := secretListCmd.RunE(secretListCmd, []string{})
	require.EqualError(t, err, "unsupported output format: yaml")
}

func TestSecretListRunEGetSecretListError(t *testing.T) {
	origFormat := secretListOutputFormat
	t.Cleanup(func() { secretListOutputFormat = origFormat })
	secretListOutputFormat = "table"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "secret list failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := secretListCmd.RunE(secretListCmd, []string{})
	require.EqualError(t, err, "secret list failed")
}

func TestPrintSecretListWithNilCreatedAt(t *testing.T) {
	list := api.ListSecretResponse{
		{SecretName: "test-secret", CreatedAt: nil},
	}
	output := captureStdout(t, func() {
		err := printSecretList(list, "table")
		require.NoError(t, err)
	})
	require.Contains(t, output, "test-secret")
}
