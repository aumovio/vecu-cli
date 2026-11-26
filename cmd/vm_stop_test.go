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

func TestVmStopRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := varVmStopCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmStopRunEApiClientCreationError(t *testing.T) {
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

	err := varVmStopCmd.RunE(varVmStopCmd, []string{"vm-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmStopRunENoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopVmNoWait
	t.Cleanup(func() { stopVmNoWait = orig })
	stopVmNoWait = true

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
		}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "vm-1", "status": "accepted", "vmId": vmID}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmStopCmd.RunE(varVmStopCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVmStopRunEStopVmError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopVmNoWait
	t.Cleanup(func() { stopVmNoWait = orig })
	stopVmNoWait = true

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
		}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "stop vm failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmStopCmd.RunE(varVmStopCmd, []string{"vm-1"})
	require.EqualError(t, err, "stop vm failed")
}

func TestVmStopRunEWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopVmNoWait
	t.Cleanup(func() { stopVmNoWait = orig })
	stopVmNoWait = false

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "vm-1", "vmId": vmID, "status": "stopped", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
		}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPut:
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "vm-1", "status": "accepted", "vmId": vmID}))
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"name": "vm-1", "vmId": vmID, "status": "stopped", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
			}))
		}
	})
	startVecuAPI8443Server(t, mux)

	err := varVmStopCmd.RunE(varVmStopCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVmStopRunEWaitPollError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopVmNoWait
	t.Cleanup(func() { stopVmNoWait = orig })
	stopVmNoWait = false

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
		}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPut:
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "vm-1", "status": "accepted", "vmId": vmID}))
		case http.MethodGet:
			w.WriteHeader(http.StatusInternalServerError)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vm poll failed"}))
		}
	})
	startVecuAPI8443Server(t, mux)

	err := varVmStopCmd.RunE(varVmStopCmd, []string{"vm-1"})
	require.EqualError(t, err, "vm poll failed")
}

func TestVmStopValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := varVmStopCmd.ValidArgsFunction(varVmStopCmd, []string{}, "vm")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
