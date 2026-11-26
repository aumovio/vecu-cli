/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestVmCommandsMetadata(t *testing.T) {
	require.Equal(t, "vm", vmCmd.Use)
	require.NotEmpty(t, vmCmd.Short)

	require.Equal(t, "generate-rdp <vmName>", varVmGenerateRdpCmd.Use)
	require.Equal(t, "id <vmName>", varVmIdCmd.Use)
	require.Equal(t, "info <vmName>", varVmInfoCmd.Use)
	require.Equal(t, "list", varVmListCmd.Use)
	require.Equal(t, "protect <vmName>", vmProtectCmd.Use)
	require.Equal(t, "refresh <vmName>", varVmRefreshCmd.Use)
	require.Equal(t, "schedule <vmName>", vmScheduleCmd.Use)
	require.Equal(t, "start <vmName>", varVmStartCmd.Use)
	require.Equal(t, "stop <vmName>", varVmStopCmd.Use)
}

func TestVmCommandsWiring(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), vmCmd)
	require.Contains(t, vmCmd.Commands(), varVmGenerateRdpCmd)
	require.Contains(t, vmCmd.Commands(), varVmIdCmd)
	require.Contains(t, vmCmd.Commands(), varVmInfoCmd)
	require.Contains(t, vmCmd.Commands(), varVmListCmd)
	require.Contains(t, vmCmd.Commands(), vmProtectCmd)
	require.Contains(t, vmCmd.Commands(), varVmRefreshCmd)
	require.Contains(t, vmCmd.Commands(), vmScheduleCmd)
	require.Contains(t, vmCmd.Commands(), varVmStartCmd)
	require.Contains(t, vmCmd.Commands(), varVmStopCmd)
}

func TestVmCommandFlags(t *testing.T) {
	refreshNoWaitFlag := varVmRefreshCmd.Flags().Lookup("no-wait")
	require.NotNil(t, refreshNoWaitFlag)
	require.Equal(t, "false", refreshNoWaitFlag.DefValue)

	startNoWaitFlag := varVmStartCmd.Flags().Lookup("no-wait")
	require.NotNil(t, startNoWaitFlag)
	require.Equal(t, "false", startNoWaitFlag.DefValue)

	stopNoWaitFlag := varVmStopCmd.Flags().Lookup("no-wait")
	require.NotNil(t, stopNoWaitFlag)
	require.Equal(t, "false", stopNoWaitFlag.DefValue)

	taskFlag := vmScheduleCmd.Flags().Lookup("task")
	require.NotNil(t, taskFlag)

	timeFlag := vmScheduleCmd.Flags().Lookup("time")
	require.NotNil(t, timeFlag)

	protectTaskFlag := vmProtectCmd.Flags().Lookup("task")
	require.NotNil(t, protectTaskFlag)

	protectTimeFlag := vmProtectCmd.Flags().Lookup("time")
	require.NotNil(t, protectTimeFlag)
}

func TestVmSingleArgCommandsRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name string
		cmd  *cobra.Command
	}{
		{name: "generate-rdp", cmd: varVmGenerateRdpCmd},
		{name: "id", cmd: varVmIdCmd},
		{name: "info", cmd: varVmInfoCmd},
		{name: "protect", cmd: vmProtectCmd},
		{name: "refresh", cmd: varVmRefreshCmd},
		{name: "start", cmd: varVmStartCmd},
		{name: "stop", cmd: varVmStopCmd},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.cmd.RunE(c.cmd, []string{})
			require.EqualError(t, err, "expected exactly one argument, got 0")

			err = c.cmd.RunE(c.cmd, []string{"one", "two"})
			require.EqualError(t, err, "expected exactly one argument, got 2")
		})
	}
}

func TestVmCommandsValidArgsFunctionWithAlreadyProvidedArg(t *testing.T) {
	cases := []struct {
		name string
		cmd  *cobra.Command
	}{
		{name: "generate-rdp", cmd: varVmGenerateRdpCmd},
		{name: "id", cmd: varVmIdCmd},
		{name: "info", cmd: varVmInfoCmd},
		{name: "refresh", cmd: varVmRefreshCmd},
		{name: "protect", cmd: vmProtectCmd},
		{name: "schedule", cmd: vmScheduleCmd},
		{name: "start", cmd: varVmStartCmd},
		{name: "stop", cmd: varVmStopCmd},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			completions, directive := c.cmd.ValidArgsFunction(c.cmd, []string{"already-present"}, "")
			require.Nil(t, completions)
			require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
		})
	}
}

func TestVmProtectFlagCompletions(t *testing.T) {
	taskCompletion, ok := vmProtectCmd.GetFlagCompletionFunc("task")
	require.True(t, ok)

	taskCompletions, taskDirective := taskCompletion(vmProtectCmd, []string{"my-vm"}, "en")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, taskDirective)
	require.Equal(t, []string{"enable"}, taskCompletions)

	timeCompletion, ok := vmProtectCmd.GetFlagCompletionFunc("time")
	require.True(t, ok)

	timeCompletions, timeDirective := timeCompletion(vmProtectCmd, []string{"my-vm"}, "a")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, timeDirective)
	require.Equal(t, []string{"at:"}, timeCompletions)

	timeCompletions, timeDirective = timeCompletion(vmProtectCmd, []string{"my-vm"}, "")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, timeDirective)
	require.Equal(t, []string{"in:", "at:", "every:"}, timeCompletions)
}

func TestVmCommandsRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	cases := []struct {
		name string
		run  func() error
	}{
		{name: "generate-rdp", run: func() error { return varVmGenerateRdpCmd.RunE(varVmGenerateRdpCmd, []string{"my-vm"}) }},
		{name: "id", run: func() error { return varVmIdCmd.RunE(varVmIdCmd, []string{"my-vm"}) }},
		{name: "info", run: func() error { return varVmInfoCmd.RunE(varVmInfoCmd, []string{"my-vm"}) }},
		{name: "list", run: func() error { return varVmListCmd.RunE(varVmListCmd, []string{}) }},
		{name: "protect", run: func() error { return vmProtectCmd.RunE(vmProtectCmd, []string{"my-vm"}) }},
		{name: "refresh", run: func() error { return varVmRefreshCmd.RunE(varVmRefreshCmd, []string{"my-vm"}) }},
		{name: "start", run: func() error { return varVmStartCmd.RunE(varVmStartCmd, []string{"my-vm"}) }},
		{name: "stop", run: func() error { return varVmStopCmd.RunE(varVmStopCmd, []string{"my-vm"}) }},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.run()
			require.EqualError(t, err, config.ErrNotConfigured.Error())
		})
	}
}

func TestVmScheduleCommandPreRunEValidation(t *testing.T) {
	originalTask := scheduleTask
	originalTime := vmScheduleTime
	t.Cleanup(func() {
		scheduleTask = originalTask
		vmScheduleTime = originalTime
	})

	scheduleTask = ""
	vmScheduleTime = ""
	err := vmScheduleCmd.PreRunE(vmScheduleCmd, []string{})
	require.EqualError(t, err, "expected exactly one argument, got 0")

	scheduleTask = "invalid"
	vmScheduleTime = ""
	err = vmScheduleCmd.PreRunE(vmScheduleCmd, []string{"my-vm"})
	require.EqualError(t, err, fmt.Sprintf("invalid value for --task: %q (allowed: %s)", scheduleTask, allowedVmScheduleTasksText()))

	scheduleTask = string(api.VmTaskParameterStart)
	vmScheduleTime = ""
	err = vmScheduleCmd.PreRunE(vmScheduleCmd, []string{"my-vm"})
	require.EqualError(t, err, fmt.Sprintf("--time is required when --task is %q", scheduleTask))

	scheduleTask = string(api.VmTaskParameterStart)
	vmScheduleTime = "later"
	err = vmScheduleCmd.PreRunE(vmScheduleCmd, []string{"my-vm"})
	require.EqualError(t, err, fmt.Sprintf("--time must use format in:<duration>, at:<datetime>, or every:<period>@<time> when --task is %q", scheduleTask))

	scheduleTask = string(api.VmTaskParameterCancel)
	vmScheduleTime = "in:30m"
	err = vmScheduleCmd.PreRunE(vmScheduleCmd, []string{"my-vm"})
	require.EqualError(t, err, fmt.Sprintf("--time must not be provided when --task is %q", scheduleTask))

	scheduleTask = string(api.VmTaskParameterStop)
	vmScheduleTime = "in:30m"
	err = vmScheduleCmd.PreRunE(vmScheduleCmd, []string{"my-vm"})
	require.NoError(t, err)
}

func TestVmScheduleCommandRunENoConfig(t *testing.T) {
	originalTask := scheduleTask
	originalTime := vmScheduleTime
	t.Cleanup(func() {
		scheduleTask = originalTask
		vmScheduleTime = originalTime
	})

	t.Setenv("HOME", t.TempDir())
	scheduleTask = string(api.VmTaskParameterStart)
	vmScheduleTime = "in:30m"

	err := vmScheduleCmd.RunE(vmScheduleCmd, []string{"my-vm"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmProtectCommandPreRunEValidation(t *testing.T) {
	originalTask := vmProtectTask
	originalTime := vmProtectTime
	t.Cleanup(func() {
		vmProtectTask = originalTask
		vmProtectTime = originalTime
	})

	vmProtectTask = ""
	vmProtectTime = ""
	err := vmProtectCmd.PreRunE(vmProtectCmd, []string{})
	require.EqualError(t, err, "expected exactly one argument, got 0")

	vmProtectTask = "invalid"
	vmProtectTime = ""
	err = vmProtectCmd.PreRunE(vmProtectCmd, []string{"my-vm"})
	require.EqualError(t, err, fmt.Sprintf("invalid value for --task: %q (allowed: %s)", vmProtectTask, allowedVmProtectTasksText()))

	vmProtectTask = string(api.VmTaskParameterEnable)
	vmProtectTime = ""
	err = vmProtectCmd.PreRunE(vmProtectCmd, []string{"my-vm"})
	require.NoError(t, err)

	vmProtectTask = string(api.VmTaskParameterDisable)
	vmProtectTime = ""
	err = vmProtectCmd.PreRunE(vmProtectCmd, []string{"my-vm"})
	require.NoError(t, err)

	vmProtectTask = string(api.VmTaskParameterEnable)
	vmProtectTime = "later"
	err = vmProtectCmd.PreRunE(vmProtectCmd, []string{"my-vm"})
	require.EqualError(t, err, "--time must use format in:<duration>, at:<datetime>, or every:<period>@<time>")

	vmProtectTask = string(api.VmTaskParameterDisable)
	vmProtectTime = "in:30m"
	err = vmProtectCmd.PreRunE(vmProtectCmd, []string{"my-vm"})
	require.NoError(t, err)
}

func TestVmProtectCommandRunENoConfig(t *testing.T) {
	originalTask := vmProtectTask
	originalTime := vmProtectTime
	t.Cleanup(func() {
		vmProtectTask = originalTask
		vmProtectTime = originalTime
	})

	t.Setenv("HOME", t.TempDir())
	vmProtectTask = string(api.VmTaskParameterEnable)
	vmProtectTime = "in:30m"

	err := vmProtectCmd.RunE(vmProtectCmd, []string{"my-vm"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestConvertIpOrShowDefault(t *testing.T) {
	require.Equal(t, "", convertIpOrShowDefault(nil))
	ip := "10.0.0.1"
	require.Equal(t, "10.0.0.1", convertIpOrShowDefault(&ip))
}

func TestConvertStartedAtTimeOrShowDefault(t *testing.T) {
	require.Equal(t, "", convertStartedAtTimeOrShowDefault(api.VmStatusResponse_StartedAt{}))

	var zeroStarted api.VmStatusResponse_StartedAt
	require.NoError(t, zeroStarted.FromVmStatusResponseStartedAt0(time.Time{}))
	require.Equal(t, "", convertStartedAtTimeOrShowDefault(zeroStarted))

	var validStarted api.VmStatusResponse_StartedAt
	require.NoError(t, validStarted.FromVmStatusResponseStartedAt0(time.Now().UTC()))
	require.NotEqual(t, "", convertStartedAtTimeOrShowDefault(validStarted))
}

func TestConvertVmEstimatedStopTimeOrShowDefault(t *testing.T) {
	require.Equal(t, "", convertVmEstimatedStopTimeOrShowDefault(nil))

	invalid := &api.VmStatusResponse_EstimatedStop{}
	require.Equal(t, "", convertVmEstimatedStopTimeOrShowDefault(invalid))

	var zeroStop api.VmStatusResponse_EstimatedStop
	require.NoError(t, zeroStop.FromVmStatusResponseEstimatedStop0(time.Time{}))
	require.Equal(t, "", convertVmEstimatedStopTimeOrShowDefault(&zeroStop))

	var validStop api.VmStatusResponse_EstimatedStop
	require.NoError(t, validStop.FromVmStatusResponseEstimatedStop0(time.Now().Add(time.Hour).UTC()))
	require.NotEqual(t, "", convertVmEstimatedStopTimeOrShowDefault(&validStop))
}

func TestPrintVmHelpers(t *testing.T) {
	require.NoError(t, printVmList(api.ListvmResponse{}))
	require.NoError(t, printVmInfo(api.VmStatusResponse{}))
}

func TestVmDeleteRunEArgumentValidation(t *testing.T) {
	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "expected at least one argument <vmName>")
}

func TestVmDeleteRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"my-vm"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmDeleteRunENoConfigMultiple(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := varVmDeleteCmd.RunE(varVmDeleteCmd, []string{"vm-1", "vm-2"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmDeleteCommandFlags(t *testing.T) {
	forceFlag := varVmDeleteCmd.Flags().Lookup("force")
	require.NotNil(t, forceFlag)
	require.Equal(t, "f", forceFlag.Shorthand)
	require.Equal(t, "false", forceFlag.DefValue)

	deleteEBSFlag := varVmDeleteCmd.Flags().Lookup("delete-ebs")
	require.NotNil(t, deleteEBSFlag)
	require.Equal(t, "true", deleteEBSFlag.DefValue)

	deleteSGFlag := varVmDeleteCmd.Flags().Lookup("delete-sg")
	require.NotNil(t, deleteSGFlag)
	require.Equal(t, "false", deleteSGFlag.DefValue)

	noWaitFlag := varVmDeleteCmd.Flags().Lookup("no-wait")
	require.NotNil(t, noWaitFlag)
	require.Equal(t, "false", noWaitFlag.DefValue)
}

func TestVmCreateRunEArgumentValidation(t *testing.T) {
	err := VmCreateCmd.RunE(VmCreateCmd, []string{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "expected exactly one argument, got 0")

	err = VmCreateCmd.RunE(VmCreateCmd, []string{"vm1", "vm2"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "expected exactly one argument, got 2")
}

func TestVmCreateRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := VmCreateCmd.RunE(VmCreateCmd, []string{"my-vm"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmCreateCommandFlags(t *testing.T) {
	configNameFlag := VmCreateCmd.Flags().Lookup("config-name")
	require.NotNil(t, configNameFlag)
	require.Equal(t, "", configNameFlag.DefValue)

	configVersionFlag := VmCreateCmd.Flags().Lookup("config-version")
	require.NotNil(t, configVersionFlag)
	require.Equal(t, "", configVersionFlag.DefValue)

	noWaitFlag := VmCreateCmd.Flags().Lookup("no-wait")
	require.NotNil(t, noWaitFlag)
	require.Equal(t, "false", noWaitFlag.DefValue)
}

func TestVmconfigDeleteRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"my-config"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmconfigGetRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := vmconfigGetCmd.RunE(vmconfigGetCmd, []string{"my-config"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmconfigListRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	cases := []struct {
		name string
		args []string
	}{
		{name: "no args", args: []string{}},
		{name: "with config name", args: []string{"my-config"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := runVMConfigList(vmconfigListCmd, c.args)
			require.EqualError(t, err, config.ErrNotConfigured.Error())
		})
	}
}

func TestVmconfigResourcesRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := vmconfigResourcesCmd.RunE(vmconfigResourcesCmd, []string{})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmStartRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := varVmStartCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmStartRunEApiClientCreationError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject("http://127.0.0.1/project/api")}))
	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache("http://127.0.0.1/project/api", &api.ServiceInfoResponse{AuthType: &authType, CliClientId: &clientID, KeycloakUrl: &emptyKeycloak, Scope: &scope}))

	err := varVmStartCmd.RunE(varVmStartCmd, []string{"vm-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmStartValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := varVmStartCmd.ValidArgsFunction(varVmStartCmd, []string{}, "vm")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmStartRunENoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startVmNoWait
	t.Cleanup(func() { startVmNoWait = orig })
	startVmNoWait = true

	mux := http.NewServeMux()
	mockVmStartEndpoints(t, mux, false, false)
	startVecuAPI8443Server(t, mux)

	err := varVmStartCmd.RunE(varVmStartCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVmStartRunEWaitPollError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startVmNoWait
	t.Cleanup(func() { startVmNoWait = orig })
	startVmNoWait = false

	mux := http.NewServeMux()
	mockVmStartEndpoints(t, mux, true, false)
	startVecuAPI8443Server(t, mux)

	err := varVmStartCmd.RunE(varVmStartCmd, []string{"vm-1"})
	require.EqualError(t, err, "vm poll failed")
}

func TestVmStartRunEWaitEstimatedStopError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startVmNoWait
	t.Cleanup(func() { startVmNoWait = orig })
	startVmNoWait = false

	mux := http.NewServeMux()
	mockVmStartEndpoints(t, mux, false, true)
	startVecuAPI8443Server(t, mux)

	err := varVmStartCmd.RunE(varVmStartCmd, []string{"vm-1"})
	require.EqualError(t, err, "failed to list VMs: vm list failed")
}

func TestVmStartRunEStartVmError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startVmNoWait
	t.Cleanup(func() { startVmNoWait = orig })
	startVmNoWait = true

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "start vm failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmStartCmd.RunE(varVmStartCmd, []string{"vm-1"})
	require.EqualError(t, err, "start vm failed")
}

func TestVmStartRunEWaitSuccessWithEstimatedStop(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startVmNoWait
	t.Cleanup(func() { startVmNoWait = orig })
	startVmNoWait = false

	mux := http.NewServeMux()
	mockVmStartEndpoints(t, mux, false, false)
	startVecuAPI8443Server(t, mux)

	err := varVmStartCmd.RunE(varVmStartCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVmRefreshRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := varVmRefreshCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmRefreshValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := varVmRefreshCmd.ValidArgsFunction(varVmRefreshCmd, []string{}, "vm")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmRefreshRunENoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := refreshVmNoWait
	t.Cleanup(func() { refreshVmNoWait = orig })
	refreshVmNoWait = true

	mux := http.NewServeMux()
	mockVmRefreshEndpoints(t, mux, false)
	startVecuAPI8443Server(t, mux)

	err := varVmRefreshCmd.RunE(varVmRefreshCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVmRefreshRunEWaitPollError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := refreshVmNoWait
	t.Cleanup(func() { refreshVmNoWait = orig })
	refreshVmNoWait = false

	mux := http.NewServeMux()
	mockVmRefreshEndpoints(t, mux, true)
	startVecuAPI8443Server(t, mux)

	err := varVmRefreshCmd.RunE(varVmRefreshCmd, []string{"vm-1"})
	require.EqualError(t, err, "vm poll failed")
}

func TestVmRefreshRunERefreshVmError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := refreshVmNoWait
	t.Cleanup(func() { refreshVmNoWait = orig })
	refreshVmNoWait = true

	vmID := "i-123"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "refresh vm failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmRefreshCmd.RunE(varVmRefreshCmd, []string{"vm-1"})
	require.EqualError(t, err, "refresh vm failed")
}

func TestVmRefreshRunEWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := refreshVmNoWait
	t.Cleanup(func() { refreshVmNoWait = orig })
	refreshVmNoWait = false

	mux := http.NewServeMux()
	mockVmRefreshEndpoints(t, mux, false)
	startVecuAPI8443Server(t, mux)

	err := varVmRefreshCmd.RunE(varVmRefreshCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVmCreateRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := VmCreateCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmCreateRunEApiClientCreationError(t *testing.T) {
	origName := createVmConfigName
	origVersion := createVmConfigVersion
	origNoWait := createVmNoWait
	t.Cleanup(func() {
		createVmConfigName = origName
		createVmConfigVersion = origVersion
		createVmNoWait = origNoWait
	})
	createVmConfigName = "cfg"
	createVmConfigVersion = ""
	createVmNoWait = true

	t.Setenv("HOME", t.TempDir())
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject("http://127.0.0.1/project/api")}))
	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache("http://127.0.0.1/project/api", &api.ServiceInfoResponse{AuthType: &authType, CliClientId: &clientID, KeycloakUrl: &emptyKeycloak, Scope: &scope}))

	err := VmCreateCmd.RunE(VmCreateCmd, []string{"vm-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmCreateRunENoWaitSuccessWithMessage(t *testing.T) {
	origName := createVmConfigName
	origVersion := createVmConfigVersion
	origNoWait := createVmNoWait
	t.Cleanup(func() {
		createVmConfigName = origName
		createVmConfigVersion = origVersion
		createVmNoWait = origNoWait
	})
	createVmConfigName = "cfg"
	createVmConfigVersion = "1.0.0"
	createVmNoWait = true

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, map[string]any{
			"displayName":   "vm-1",
			"configName":    "cfg",
			"configVersion": "1.0.0",
		}, requestBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"displayName": "vm-1", "status": "accepted", "message": "queued"}))
	})
	startVecuAPI8443Server(t, mux)

	err := VmCreateCmd.RunE(VmCreateCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVmCreateRunEWaitPollError(t *testing.T) {
	origName := createVmConfigName
	origVersion := createVmConfigVersion
	origNoWait := createVmNoWait
	t.Cleanup(func() {
		createVmConfigName = origName
		createVmConfigVersion = origVersion
		createVmNoWait = origNoWait
	})
	createVmConfigName = "cfg"
	createVmConfigVersion = ""
	createVmNoWait = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"displayName": "vm-1", "status": "accepted"}))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vm poll failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := VmCreateCmd.RunE(VmCreateCmd, []string{"vm-1"})
	require.EqualError(t, err, "failed to list VMs: vm poll failed")
}

func TestVmCreateRunECreateVmError(t *testing.T) {
	origName := createVmConfigName
	origVersion := createVmConfigVersion
	origNoWait := createVmNoWait
	t.Cleanup(func() {
		createVmConfigName = origName
		createVmConfigVersion = origVersion
		createVmNoWait = origNoWait
	})
	createVmConfigName = "cfg"
	createVmConfigVersion = ""
	createVmNoWait = true

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "create vm failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := VmCreateCmd.RunE(VmCreateCmd, []string{"vm-1"})
	require.EqualError(t, err, "create vm failed")
}

func TestVmCreateRunEWaitSuccessNoMessage(t *testing.T) {
	origName := createVmConfigName
	origVersion := createVmConfigVersion
	origNoWait := createVmNoWait
	t.Cleanup(func() {
		createVmConfigName = origName
		createVmConfigVersion = origVersion
		createVmNoWait = origNoWait
	})
	createVmConfigName = "cfg"
	createVmConfigVersion = ""
	createVmNoWait = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	vmID := "i-123"
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			var requestBody map[string]any
			require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
			require.Equal(t, "vm-1", requestBody["displayName"])
			require.Equal(t, "cfg", requestBody["configName"])
			_, hasConfigVersion := requestBody["configVersion"]
			require.False(t, hasConfigVersion)
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"displayName": "vm-1", "status": "accepted"}))
			return
		}
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": ""}))
	})
	startVecuAPI8443Server(t, mux)

	err := VmCreateCmd.RunE(VmCreateCmd, []string{"vm-1"})
	require.NoError(t, err)
}

func TestVersionRunEApiClientCreationError(t *testing.T) {
	origClientOnly := clientonly
	t.Cleanup(func() { clientonly = origClientOnly })
	clientonly = false

	t.Setenv("HOME", t.TempDir())
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject("http://127.0.0.1/project/api")}))
	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache("http://127.0.0.1/project/api", &api.ServiceInfoResponse{AuthType: &authType, CliClientId: &clientID, KeycloakUrl: &emptyKeycloak, Scope: &scope}))

	output := captureStdout(t, func() {
		err := versionCmd.RunE(versionCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "Cli Version: unreleased")
	require.Contains(t, output, "Backend Version: unavailable (keycloak URL missing in service info)")
	require.Contains(t, output, "VecuCreator Version: unavailable (keycloak URL missing in service info)")

	err := error(nil)
	require.NoError(t, err)
}

func TestVersionRunEVersionInfoErrorAndEmptySuccess(t *testing.T) {
	origClientOnly := clientonly
	t.Cleanup(func() { clientonly = origClientOnly })
	clientonly = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	call := 0
	mux.HandleFunc("/project/api/v1/versioninfo", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		call++
		w.Header().Set("Content-Type", "application/json")
		if call == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "version failed"}))
			return
		}
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"backendversion": "", "vecucreatorversion": ""}))
	})
	startVecuAPI8443Server(t, mux)

	firstOutput := captureStdout(t, func() {
		err := versionCmd.RunE(versionCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, firstOutput, "Cli Version: unreleased")
	require.Contains(t, firstOutput, "Backend Version: unavailable (version failed)")
	require.Contains(t, firstOutput, "VecuCreator Version: unavailable (version failed)")

	secondOutput := captureStdout(t, func() {
		err := versionCmd.RunE(versionCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, secondOutput, "Cli Version: unreleased")
	require.Contains(t, secondOutput, "Backend Version: unavailable (empty response)")
	require.Contains(t, secondOutput, "VecuCreator Version: unavailable (empty response)")
}

func TestVersionRunENonEmptySuccess(t *testing.T) {
	origClientOnly := clientonly
	t.Cleanup(func() { clientonly = origClientOnly })
	clientonly = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/versioninfo", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"backendversion": "1.2.3", "vecucreatorversion": "4.5.6"}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := versionCmd.RunE(versionCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "Cli Version: unreleased")
	require.Contains(t, output, "Backend Version: 1.2.3")
	require.Contains(t, output, "VecuCreator Version: 4.5.6")

	err := error(nil)
	require.NoError(t, err)
}

func mockVmStartEndpoints(t *testing.T, mux *http.ServeMux, failPoll bool, failEstimatedStop bool) {
	t.Helper()

	vmID := "i-123"
	now := time.Now().Add(1 * time.Hour).UTC().Format(time.RFC3339)
	listCalls := 0

	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		listCalls++
		if failEstimatedStop && listCalls >= 3 {
			w.WriteHeader(http.StatusInternalServerError)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vm list failed"}))
			return
		}
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name":          "vm-1",
			"vmId":          vmID,
			"status":        "running",
			"statusDetails": "",
			"username":      "u",
			"vmType":        "win",
			"vmVersion":     "v1",
			"connectionUrl": "",
			"estimatedStop": now,
		}}))
	})

	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPut:
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "vm-1", "status": "accepted", "vmId": vmID, "message": "ok"}))
		case http.MethodGet:
			if failPoll {
				w.WriteHeader(http.StatusInternalServerError)
				require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vm poll failed"}))
				return
			}
			w.WriteHeader(http.StatusOK)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"name":          "vm-1",
				"vmId":          vmID,
				"status":        "running",
				"statusDetails": "",
				"username":      "u",
				"vmType":        "win",
				"vmVersion":     "v1",
				"connectionUrl": "",
			}))
		default:
			t.Fatalf("unexpected method on vm id endpoint: %s", r.Method)
		}
	})
}

func mockVmRefreshEndpoints(t *testing.T, mux *http.ServeMux, failPoll bool) {
	t.Helper()
	vmID := "i-123"

	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name":          "vm-1",
			"vmId":          vmID,
			"status":        "running",
			"statusDetails": "",
			"username":      "u",
			"vmType":        "win",
			"vmVersion":     "v1",
			"connectionUrl": "",
		}}))
	})

	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"name": "vm-1", "status": "accepted", "vmId": vmID, "message": "ok"}))
			return
		}
		require.Equal(t, http.MethodGet, r.Method)
		if failPoll {
			w.WriteHeader(http.StatusInternalServerError)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vm poll failed"}))
			return
		}
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"name":          "vm-1",
			"vmId":          vmID,
			"status":        "running",
			"statusDetails": "",
			"username":      "u",
			"vmType":        "win",
			"vmVersion":     "v1",
			"connectionUrl": "",
		}))
	})
}
