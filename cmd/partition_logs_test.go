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

func TestPartitionLogsRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := partitionLogsCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestPartitionLogsRunEApiClientCreationError(t *testing.T) {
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

	err := partitionLogsCmd.RunE(partitionLogsCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestPartitionLogsRunEGetVecuIdError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vecu not found"}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionLogsCmd.RunE(partitionLogsCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "vecu not found")
}

func TestPartitionLogsValidArgsFunctionBranches(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	completions, directive := partitionLogsCmd.ValidArgsFunction(partitionLogsCmd, []string{}, "vec")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionLogsCmd.ValidArgsFunction(partitionLogsCmd, []string{"vecu-1"}, "par")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
