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

func TestVmIdRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := varVmIdCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmIdRunEApiClientCreationError(t *testing.T) {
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

	err := varVmIdCmd.RunE(varVmIdCmd, []string{"vm-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmIdRunESuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	vmID := "i-abc123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
		}}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := varVmIdCmd.RunE(varVmIdCmd, []string{"vm-1"})
		require.NoError(t, err)
	})
	require.Contains(t, output, vmID)
}

func TestVmIdRunEGetVmIdError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmIdCmd.RunE(varVmIdCmd, []string{"vm-1"})
	require.Error(t, err)
}
