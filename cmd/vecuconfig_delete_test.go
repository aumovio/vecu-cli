/*
Copyright 2025 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestVecuconfigDeleteRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := vecuconfigDeleteCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVecuconfigDeleteRunEApiClientCreationError(t *testing.T) {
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

	err := vecuconfigDeleteCmd.RunE(vecuconfigDeleteCmd, []string{"my-config"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVecuconfigDeleteRunEDeleteError(t *testing.T) {
	origVersion := vecuConfigVersion
	t.Cleanup(func() { vecuConfigVersion = origVersion })
	vecuConfigVersion = "1.0.0"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config/my-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "delete config failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vecuconfigDeleteCmd.RunE(vecuconfigDeleteCmd, []string{"my-config"})
	require.EqualError(t, err, "delete config failed")
}

func TestVecuconfigDeleteRunESuccessAllVersionsOk(t *testing.T) {
	origVersion := vecuConfigVersion
	t.Cleanup(func() { vecuConfigVersion = origVersion })
	vecuConfigVersion = "1.0.0"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config/my-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"configName": "my-config",
			"deletedVersions": []map[string]any{
				{"version": "1.0.0", "statusCode": 200, "message": "deleted"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vecuconfigDeleteCmd.RunE(vecuconfigDeleteCmd, []string{"my-config"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "DELETE vECU Configuration my-config")
}

func TestVecuconfigDeleteRunEPartialFailure(t *testing.T) {
	origVersion := vecuConfigVersion
	t.Cleanup(func() { vecuConfigVersion = origVersion })
	vecuConfigVersion = "1.0.0"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config/my-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"configName": "my-config",
			"deletedVersions": []map[string]any{
				{"version": "1.0.0", "statusCode": 400, "message": "version in use"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := vecuconfigDeleteCmd.RunE(vecuconfigDeleteCmd, []string{"my-config"})
	require.EqualError(t, err, "errors occurred during deletion")
}

func TestVecuconfigDeleteVersionFlagCompletion(t *testing.T) {
	completion, ok := vecuconfigDeleteCmd.GetFlagCompletionFunc("version")
	require.True(t, ok)

	completions, directive := completion(vecuconfigDeleteCmd, []string{}, "v")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	t.Setenv("HOME", t.TempDir())
	completions, directive = completion(vecuconfigDeleteCmd, []string{"cfg"}, "v")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
