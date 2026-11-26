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

func TestVecuconfigListRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := vecuconfigListCmd.RunE(cmd, []string{"arg1", "arg2"})
	require.EqualError(t, err, "usage failed")
}

func TestVecuconfigListRunEApiClientCreationError(t *testing.T) {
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

	err := vecuconfigListCmd.RunE(vecuconfigListCmd, []string{})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVecuconfigListRunESuccess(t *testing.T) {
	origOutput := outputFormat
	origAll := showAllVersions
	t.Cleanup(func() {
		outputFormat = origOutput
		showAllVersions = origAll
	})
	outputFormat = "table"
	showAllVersions = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	now := time.Now().UTC()
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		inst := "large"
		cfgName := api.ConfigName("my-config")
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{
				"configName": cfgName,
				"versions": []map[string]any{
					{"version": "1.0.0", "instanceType": inst, "releaseDate": now.Format(time.RFC3339)},
					{"version": "2.0.0", "instanceType": inst, "releaseDate": now.Format(time.RFC3339)},
				},
			},
		}))
	})
	mux.HandleFunc("/project/api/v1/quota", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"defaultQuotaForVecuConfigs":       5,
			"quotaForCustomConfigurationVecus": 3,
			"quotasForEachVecuConfig":          []map[string]any{},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vecuconfigListCmd.RunE(vecuconfigListCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "my-config")
}

func TestVecuconfigListRunEAllVersionsSuccess(t *testing.T) {
	origOutput := outputFormat
	origAll := showAllVersions
	t.Cleanup(func() {
		outputFormat = origOutput
		showAllVersions = origAll
	})
	outputFormat = "json"
	showAllVersions = true

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	now := time.Now().UTC()
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		inst := "large"
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{
				"configName": "my-config",
				"versions": []map[string]any{
					{"version": "1.0.0", "instanceType": inst, "releaseDate": now.Format(time.RFC3339)},
					{"version": "2.0.0", "instanceType": inst, "releaseDate": now.Format(time.RFC3339)},
				},
			},
		}))
	})
	mux.HandleFunc("/project/api/v1/quota", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"defaultQuotaForVecuConfigs":       5,
			"quotaForCustomConfigurationVecus": 3,
			"quotasForEachVecuConfig":          []map[string]any{},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vecuconfigListCmd.RunE(vecuconfigListCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "my-config")
	require.Contains(t, output, "1.0.0")
	require.Contains(t, output, "2.0.0")
}

func TestVecuconfigListRunEGetConfigListError(t *testing.T) {
	origOutput := outputFormat
	origAll := showAllVersions
	t.Cleanup(func() {
		outputFormat = origOutput
		showAllVersions = origAll
	})
	outputFormat = "table"
	showAllVersions = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "list failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vecuconfigListCmd.RunE(vecuconfigListCmd, []string{})
	require.EqualError(t, err, "list failed")
}

func TestVecuconfigListRunEFilterByName(t *testing.T) {
	origOutput := outputFormat
	origAll := showAllVersions
	t.Cleanup(func() {
		outputFormat = origOutput
		showAllVersions = origAll
	})
	outputFormat = "table"
	showAllVersions = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	now := time.Now().UTC()
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		inst := "large"
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{
				"configName": "cfg1",
				"versions":   []map[string]any{{"version": "1.0.0", "instanceType": inst, "releaseDate": now.Format(time.RFC3339)}},
			},
			{
				"configName": "cfg2",
				"versions":   []map[string]any{{"version": "2.0.0", "instanceType": inst, "releaseDate": now.Format(time.RFC3339)}},
			},
		}))
	})
	mux.HandleFunc("/project/api/v1/quota", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"defaultQuotaForVecuConfigs":       5,
			"quotaForCustomConfigurationVecus": 3,
			"quotasForEachVecuConfig":          []map[string]any{},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vecuconfigListCmd.RunE(vecuconfigListCmd, []string{"cfg1"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "cfg1")
}

func TestVecuconfigListOutputFlagCompletion(t *testing.T) {
	completion, ok := vecuconfigListCmd.GetFlagCompletionFunc("output")
	require.True(t, ok)

	completions, directive := completion(vecuconfigListCmd, []string{}, "")
	require.Equal(t, []string{"table", "json"}, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
