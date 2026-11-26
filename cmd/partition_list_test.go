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

func TestPartitionListRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := partitionListCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestPartitionListRunEApiClientCreationError(t *testing.T) {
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

	err := partitionListCmd.RunE(partitionListCmd, []string{"vecu-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestPartitionListRunESuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		var podState api.PODState
		require.NoError(t, podState.FromRUNNING(api.RUNNING{}))
		var vecuState api.VECUState
		require.NoError(t, vecuState.FromACTIVE(api.ACTIVE{}))
		status := api.VECUStatusResponse{
			DisplayName: "vecu-1",
			VecuId:      "id-1",
			State:       vecuState,
			DevicePartitions: &[]api.DevicePartition{
				{PartitionName: "linux", PartitionType: "licoos", K8sPodStatus: &podState},
				{PartitionName: "android", PartitionType: "android", K8sPodStatus: &podState},
			},
		}
		require.NoError(t, json.NewEncoder(w).Encode(status))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := partitionListCmd.RunE(partitionListCmd, []string{"vecu-1"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "linux")
	require.Contains(t, output, "android")
}

func TestPartitionListRunEGetPartitionsError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "partition list failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionListCmd.RunE(partitionListCmd, []string{"vecu-1"})
	require.EqualError(t, err, "partition list failed")
}

func TestPartitionListValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := partitionListCmd.ValidArgsFunction(partitionListCmd, []string{}, "ve")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
