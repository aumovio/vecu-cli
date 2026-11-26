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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVmProtectCommandRunEApiClientCreationError(t *testing.T) {
	originalTask := vmProtectTask
	originalTime := vmProtectTime
	t.Cleanup(func() {
		vmProtectTask = originalTask
		vmProtectTime = originalTime
	})

	vmProtectTask = string(api.VmTaskParameterEnable)
	vmProtectTime = ""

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

	err := vmProtectCmd.RunE(vmProtectCmd, []string{"my-vm"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmProtectCommandRunEEnableSuccess(t *testing.T) {
	originalTask := vmProtectTask
	originalTime := vmProtectTime
	t.Cleanup(func() {
		vmProtectTask = originalTask
		vmProtectTime = originalTime
	})

	vmProtectTask = string(api.VmTaskParameterEnable)
	vmProtectTime = ""

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "my-vm", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
		}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "my-vm", "status": "accepted", "vmId": vmID}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vmProtectCmd.RunE(vmProtectCmd, []string{"my-vm"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "VM PROTECT (enable) requested")
}

func TestVmProtectCommandRunEDisableWithTimeSuccess(t *testing.T) {
	originalTask := vmProtectTask
	originalTime := vmProtectTime
	t.Cleanup(func() {
		vmProtectTask = originalTask
		vmProtectTime = originalTime
	})

	vmProtectTask = string(api.VmTaskParameterDisable)
	vmProtectTime = "in:30m"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "my-vm", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
		}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "my-vm", "status": "accepted", "vmId": vmID}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vmProtectCmd.RunE(vmProtectCmd, []string{"my-vm"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "VM PROTECT (disable) requested")
}

func TestVmProtectCommandRunEProtectVmError(t *testing.T) {
	originalTask := vmProtectTask
	originalTime := vmProtectTime
	t.Cleanup(func() {
		vmProtectTask = originalTask
		vmProtectTime = originalTime
	})

	vmProtectTask = string(api.VmTaskParameterEnable)
	vmProtectTime = ""

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "my-vm", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
		}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "protect failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmProtectCmd.RunE(vmProtectCmd, []string{"my-vm"})
	require.EqualError(t, err, "protect failed")
}

func TestVmProtectCommandRunEArgumentValidationInRunE(t *testing.T) {
	originalTask := vmProtectTask
	t.Cleanup(func() { vmProtectTask = originalTask })
	vmProtectTask = string(api.VmTaskParameterEnable)

	err := vmProtectCmd.RunE(vmProtectCmd, []string{})
	require.EqualError(t, err, "expected exactly one argument, got 0")
}

func TestIsValidVmProtectTask(t *testing.T) {
	assert.True(t, isValidVmProtectTask("enable"))
	assert.True(t, isValidVmProtectTask("disable"))
	assert.False(t, isValidVmProtectTask(""))
	assert.False(t, isValidVmProtectTask("restart"))
}

func TestAllowedVmProtectTasksText(t *testing.T) {
	result := allowedVmProtectTasksText()
	assert.Contains(t, result, "enable")
	assert.Contains(t, result, "disable")
}

func TestFilterVmProtectPrefix(t *testing.T) {
	require.Equal(t, []string{"enable"}, filterVmProtectPrefix([]string{"enable", "disable"}, "en"))
	require.Equal(t, []string{}, filterVmProtectPrefix([]string{"enable", "disable"}, "x"))
}

func TestVmProtectTaskCompletionValues(t *testing.T) {
	values := vmProtectTaskCompletionValues()
	require.Len(t, values, 2)
	require.Contains(t, values, "enable")
	require.Contains(t, values, "disable")
}

func TestVmProtectPreRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })

	originalTask := vmProtectTask
	t.Cleanup(func() { vmProtectTask = originalTask })
	vmProtectTask = ""

	err := vmProtectCmd.PreRunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}
