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

	"github.com/stretchr/testify/require"
)

func TestVmListRunEApiClientCreationError(t *testing.T) {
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

	err := varVmListCmd.RunE(varVmListCmd, []string{})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmListRunESuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"name": "vm-1", "vmId": "i-1", "status": "running", "statusDetails": "", "username": "admin", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""},
			{"name": "vm-2", "vmId": "i-2", "status": "stopped", "statusDetails": "", "username": "user", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := varVmListCmd.RunE(varVmListCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "vm-1")
	require.Contains(t, output, "vm-2")
	require.Contains(t, output, "running")
	require.Contains(t, output, "stopped")
}

func TestVmListRunEGetListVmsError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vm list failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmListCmd.RunE(varVmListCmd, []string{})
	require.EqualError(t, err, "vm list failed")
}
