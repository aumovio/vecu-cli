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

func TestVecuconfigGetQuotaRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := vecuconfigGetQuotaCmd.RunE(cmd, []string{"arg1", "arg2"})
	require.EqualError(t, err, "usage failed")
}

func TestVecuconfigGetQuotaRunEApiClientCreationError(t *testing.T) {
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

	err := vecuconfigGetQuotaCmd.RunE(vecuconfigGetQuotaCmd, []string{})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVecuconfigGetQuotaRunEAllQuotasSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/quota", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"defaultQuotaForVecuConfigs":       5,
			"quotaForCustomConfigurationVecus": 3,
			"quotasForEachVecuConfig": []map[string]any{
				{"configName": "cfg1", "quota": 5, "remainingAllowance": 3},
				{"configName": "cfg2", "quota": 10, "remainingAllowance": 7},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vecuconfigGetQuotaCmd.RunE(vecuconfigGetQuotaCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "DefaultQuotaForVecuConfigs: 5")
	require.Contains(t, output, "cfg1")
	require.Contains(t, output, "cfg2")
}

func TestVecuconfigGetQuotaRunESingleConfigSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/quota/cfg1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"quotaForThisVecuConfig": 5,
			"remainingAllowance":     3,
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vecuconfigGetQuotaCmd.RunE(vecuconfigGetQuotaCmd, []string{"cfg1"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "cfg1")
}

func TestVecuconfigGetQuotaRunEAllQuotasError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/quota", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "quota error"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vecuconfigGetQuotaCmd.RunE(vecuconfigGetQuotaCmd, []string{})
	require.EqualError(t, err, "quota error")
}

func TestVecuconfigGetQuotaRunESingleConfigError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/quota/cfg1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "quota not found"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vecuconfigGetQuotaCmd.RunE(vecuconfigGetQuotaCmd, []string{"cfg1"})
	require.EqualError(t, err, "quota not found")
}

func TestVecuconfigGetQuotaValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := vecuconfigGetQuotaCmd.ValidArgsFunction(vecuconfigGetQuotaCmd, []string{}, "cfg")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
