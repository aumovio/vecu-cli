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

func TestVmScheduleCommandPreRunEExtendWithInvalidFormat(t *testing.T) {
	originalTask := scheduleTask
	originalTime := vmScheduleTime
	t.Cleanup(func() {
		scheduleTask = originalTask
		vmScheduleTime = originalTime
	})

	scheduleTask = string(api.VmTaskParameterExtend)
	vmScheduleTime = "in:30m"
	err := vmScheduleCmd.PreRunE(vmScheduleCmd, []string{"my-vm"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--time must use delta format")
}

func TestVmScheduleCommandRunEApiClientCreationError(t *testing.T) {
	originalTask := scheduleTask
	originalTime := vmScheduleTime
	t.Cleanup(func() {
		scheduleTask = originalTask
		vmScheduleTime = originalTime
	})

	scheduleTask = string(api.VmTaskParameterStart)
	vmScheduleTime = "in:30m"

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

	err := vmScheduleCmd.RunE(vmScheduleCmd, []string{"my-vm"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmScheduleCommandRunESuccess(t *testing.T) {
	originalTask := scheduleTask
	originalTime := vmScheduleTime
	t.Cleanup(func() {
		scheduleTask = originalTask
		vmScheduleTime = originalTime
	})

	scheduleTask = string(api.VmTaskParameterStart)
	vmScheduleTime = "in:30m"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "my-vm", "vmId": vmID, "status": "stopped", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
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
		err := vmScheduleCmd.RunE(vmScheduleCmd, []string{"my-vm"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "VM SCHEDULE (start) requested")
}

func TestVmScheduleCommandRunEScheduleError(t *testing.T) {
	originalTask := scheduleTask
	originalTime := vmScheduleTime
	t.Cleanup(func() {
		scheduleTask = originalTask
		vmScheduleTime = originalTime
	})

	scheduleTask = string(api.VmTaskParameterStop)
	vmScheduleTime = "in:1h"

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
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "schedule failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmScheduleCmd.RunE(vmScheduleCmd, []string{"my-vm"})
	require.EqualError(t, err, "schedule failed")
}

func TestVmScheduleCommandRunECancelNoTime(t *testing.T) {
	originalTask := scheduleTask
	originalTime := vmScheduleTime
	t.Cleanup(func() {
		scheduleTask = originalTask
		vmScheduleTime = originalTime
	})

	scheduleTask = string(api.VmTaskParameterCancel)
	vmScheduleTime = ""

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
		err := vmScheduleCmd.RunE(vmScheduleCmd, []string{"my-vm"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "VM SCHEDULE (cancel) requested")
}

func TestVmScheduleCommandPreRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })

	originalTask := scheduleTask
	originalTime := vmScheduleTime
	t.Cleanup(func() {
		scheduleTask = originalTask
		vmScheduleTime = originalTime
	})
	scheduleTask = ""
	vmScheduleTime = ""

	err := vmScheduleCmd.PreRunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmScheduleFlagCompletions(t *testing.T) {
	taskCompletion, ok := vmScheduleCmd.GetFlagCompletionFunc("task")
	require.True(t, ok)

	completions, directive := taskCompletion(vmScheduleCmd, []string{"my-vm"}, "st")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	require.Equal(t, []string{"start", "stop"}, completions)

	timeCompletion, ok := vmScheduleCmd.GetFlagCompletionFunc("time")
	require.True(t, ok)

	cmd := &cobra.Command{}
	cmd.Flags().String("task", "", "")

	require.NoError(t, cmd.Flags().Set("task", "start"))
	completions, directive = timeCompletion(cmd, []string{"my-vm"}, "a")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	require.Equal(t, []string{"at:"}, completions)

	require.NoError(t, cmd.Flags().Set("task", "extend"))
	completions, directive = timeCompletion(cmd, []string{"my-vm"}, "")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	require.Equal(t, []string{"5m", "30m", "2h"}, completions)

	require.NoError(t, cmd.Flags().Set("task", "cancel"))
	completions, directive = timeCompletion(cmd, []string{"my-vm"}, "")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	require.Nil(t, completions)
}

func TestIsValidVmScheduleTask(t *testing.T) {
	assert.True(t, isValidVmScheduleTask("start"))
	assert.True(t, isValidVmScheduleTask("stop"))
	assert.True(t, isValidVmScheduleTask("extend"))
	assert.True(t, isValidVmScheduleTask("cancel"))
	assert.False(t, isValidVmScheduleTask(""))
	assert.False(t, isValidVmScheduleTask("restart"))
}

func TestAllowedVmScheduleTasksText(t *testing.T) {
	result := allowedVmScheduleTasksText()
	assert.Contains(t, result, "start")
	assert.Contains(t, result, "stop")
	assert.Contains(t, result, "extend")
	assert.Contains(t, result, "cancel")
}

func TestFilterVmSchedulePrefix(t *testing.T) {
	require.Equal(t, []string{"start", "stop"}, filterVmSchedulePrefix([]string{"start", "stop", "extend"}, "st"))
	require.Equal(t, []string{}, filterVmSchedulePrefix([]string{"start", "stop"}, "x"))
}

func TestVmScheduleTaskCompletionValues(t *testing.T) {
	values := vmScheduleTaskCompletionValues()
	require.Len(t, values, 4)
	require.Contains(t, values, "start")
}
