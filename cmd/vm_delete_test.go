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

func TestVmDeleteRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := varVmDeleteCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmDeleteRunEApiClientCreationError(t *testing.T) {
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

	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"vm-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmDeleteRunESingleNoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origForce := vmForceDelete
	origEBS := vmDeleteEBS
	origSG := vmDeleteSG
	origNoWait := vmDeleteNoWait
	t.Cleanup(func() {
		vmForceDelete = origForce
		vmDeleteEBS = origEBS
		vmDeleteSG = origSG
		vmDeleteNoWait = origNoWait
	})
	vmForceDelete = false
	vmDeleteEBS = true
	vmDeleteSG = false
	vmDeleteNoWait = true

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
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "vm-1", "status": "accepted", "vmId": vmID}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVmDeleteRunESingleDeleteError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := vmDeleteNoWait
	t.Cleanup(func() { vmDeleteNoWait = origNoWait })
	vmDeleteNoWait = true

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
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "delete vm failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"vm-1"})
	require.EqualError(t, err, "delete vm failed")
}

func TestVmDeleteRunESingleWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := vmDeleteNoWait
	t.Cleanup(func() { vmDeleteNoWait = origNoWait })
	vmDeleteNoWait = false

	vmID := "i-123"
	getCallCount := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		getCallCount++
		if getCallCount <= 1 {
			// First call: GetVmId needs the VM in the list
			require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
				"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
			}}))
		} else {
			// Second call onwards: PollForVmDisappeared — VM is gone
			require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{}))
		}
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "vm-1", "status": "accepted", "vmId": vmID}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVmDeleteRunEMultipleNoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := vmDeleteNoWait
	t.Cleanup(func() { vmDeleteNoWait = origNoWait })
	vmDeleteNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
				{"name": "vm-1", "vmId": "i-1", "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""},
				{"name": "vm-2", "vmId": "i-2", "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""},
			}))
		case http.MethodDelete:
			w.WriteHeader(http.StatusMultiStatus)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"deleted": []string{"i-1", "i-2"},
				"failed":  []map[string]any{},
			}))
		}
	})
	startVecuAPI8443Server(t, mux)

	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"vm-1", "vm-2"})
	require.NoError(t, err)
}

func TestVmDeleteRunEMultipleBulkDeleteError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := vmDeleteNoWait
	t.Cleanup(func() { vmDeleteNoWait = origNoWait })
	vmDeleteNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
				{"name": "vm-1", "vmId": "i-1", "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""},
				{"name": "vm-2", "vmId": "i-2", "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""},
			}))
		case http.MethodDelete:
			w.WriteHeader(http.StatusInternalServerError)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "bulk delete failed"}))
		}
	})
	startVecuAPI8443Server(t, mux)

	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"vm-1", "vm-2"})
	require.EqualError(t, err, "bulk delete failed")
}

func TestVmDeleteRunEMultipleWithFailedEntries(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := vmDeleteNoWait
	t.Cleanup(func() { vmDeleteNoWait = origNoWait })
	vmDeleteNoWait = true

	reason := "protected"
	vmID := "i-2"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
				{"name": "vm-1", "vmId": "i-1", "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""},
				{"name": "vm-2", "vmId": "i-2", "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""},
			}))
		case http.MethodDelete:
			w.WriteHeader(http.StatusMultiStatus)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"deleted": []string{"i-1"},
				"failed":  []map[string]any{{"vmId": vmID, "reason": reason}},
			}))
		}
	})
	startVecuAPI8443Server(t, mux)

	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"vm-1", "vm-2"})
	require.EqualError(t, err, "errors occurred during VM deletion")
}

func TestVmDeleteRunEMultipleGetVmIdError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := vmDeleteNoWait
	t.Cleanup(func() { vmDeleteNoWait = origNoWait })
	vmDeleteNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// Return empty list so GetVmId will fail
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"vm-1", "vm-2"})
	require.Error(t, err)
}

func TestVmDeleteValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := varVmDeleteCmd.ValidArgsFunction(varVmDeleteCmd, []string{}, "vm")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
