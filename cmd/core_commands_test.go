/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func captureStdout(t *testing.T, run func()) string {
	t.Helper()

	originalStdout := os.Stdout
	readPipe, writePipe, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = writePipe

	t.Cleanup(func() {
		os.Stdout = originalStdout
	})

	run()

	require.NoError(t, writePipe.Close())
	os.Stdout = originalStdout

	output, err := io.ReadAll(readPipe)
	require.NoError(t, err)
	require.NoError(t, readPipe.Close())

	return string(output)
}

func TestCoreCommandsMetadata(t *testing.T) {
	require.Equal(t, "id <vecuName>", idCmd.Use)
	require.NotEmpty(t, idCmd.Short)

	require.Equal(t, "list", listCmd.Use)
	require.NotEmpty(t, listCmd.Short)

	require.Equal(t, "start <vecuName>", startCmd.Use)
	require.NotEmpty(t, startCmd.Short)

	require.Equal(t, "stop <vecuName>...", stopCmd.Use)
	require.NotEmpty(t, stopCmd.Short)

	require.Equal(t, "version", versionCmd.Use)
	require.NotEmpty(t, versionCmd.Short)
}

func TestCoreCommandsWiringToRoot(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), idCmd)
	require.Contains(t, rootCmd.Commands(), listCmd)
	require.Contains(t, rootCmd.Commands(), startCmd)
	require.Contains(t, rootCmd.Commands(), stopCmd)
	require.Contains(t, rootCmd.Commands(), versionCmd)
}

func TestCoreCommandsFlags(t *testing.T) {
	startNoWaitFlag := startCmd.Flags().Lookup("no-wait")
	require.NotNil(t, startNoWaitFlag)
	require.Equal(t, "false", startNoWaitFlag.DefValue)

	stopNoWaitFlag := stopCmd.Flags().Lookup("no-wait")
	require.NotNil(t, stopNoWaitFlag)
	require.Equal(t, "false", stopNoWaitFlag.DefValue)

	clientFlag := versionCmd.Flags().Lookup("client")
	require.NotNil(t, clientFlag)
	require.Equal(t, "false", clientFlag.DefValue)
}

func TestSafeStr(t *testing.T) {
	require.Equal(t, "", safeStr(nil))
	v := "hello"
	require.Equal(t, "hello", safeStr(&v))
}

func TestConvertVecuEstimatedStopTimeOrShowDefault(t *testing.T) {
	require.Equal(t, "", convertVecuEstimatedStopTimeOrShowDefault(nil))

	invalid := &api.VECUStatusResponse_EstimatedStop{}
	require.Equal(t, "", convertVecuEstimatedStopTimeOrShowDefault(invalid))

	var valid api.VECUStatusResponse_EstimatedStop
	require.NoError(t, valid.FromVECUStatusResponseEstimatedStop0(time.Now().Add(time.Hour).UTC()))
	require.NotEqual(t, "", convertVecuEstimatedStopTimeOrShowDefault(&valid))
}

func TestPrintVecuList(t *testing.T) {
	require.NoError(t, printVecuList(api.ListVECUResponse{}))

	var vecuState api.VECUState
	require.NoError(t, vecuState.FromACTIVE(api.ACTIVE{}))
	createdAt := time.Now().UTC()
	estimatedStop := api.VECUStatusResponse_EstimatedStop{}
	require.NoError(t, estimatedStop.FromVECUStatusResponseEstimatedStop0(time.Now().Add(time.Hour).UTC()))

	cfgName := "cfg"
	cfgVersion := "1.0.0"
	vecu := api.VECUStatusResponse{
		DisplayName: "v1",
		VecuId:      "id-1",
		State:       vecuState,
		Configuration: &struct {
			ConfigName   *string              `json:"configName,omitempty"`
			InstanceType *string              `json:"instanceType,omitempty"`
			Partitions   *[]api.PartitionName `json:"partitions,omitempty"`
			Version      *string              `json:"version,omitempty"`
		}{
			ConfigName: &cfgName,
			Version:    &cfgVersion,
		},
		CreatedAt:     &createdAt,
		EstimatedStop: &estimatedStop,
	}
	require.NoError(t, printVecuList(api.ListVECUResponse{vecu}))
}

func TestStartCommandRunEArgumentValidation(t *testing.T) {
	err := startCmd.RunE(startCmd, []string{})
	require.EqualError(t, err, "expected exactly one argument, got 0")

	err = startCmd.RunE(startCmd, []string{"one", "two"})
	require.EqualError(t, err, "expected exactly one argument, got 2")
}

func TestStartCommandRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return assertErr("usage failed") })

	err := startCmd.RunE(cmd, []string{})

	require.EqualError(t, err, "usage failed")
}

func TestStartCommandRunEApiClientCreationError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, config.SaveConfig(&config.Config{
		CurrentProject: config.NewVecuProject("http://127.0.0.1/project/api"),
	}))

	err := startCmd.RunE(startCmd, []string{"my-vecu"})

	require.Error(t, err)
}

func TestStartCommandValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	completions, directive := startCmd.ValidArgsFunction(startCmd, []string{}, "vecu")

	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestStartCommandRunEStartError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	originalNoWait := startNoWait
	startNoWait = true
	t.Cleanup(func() { startNoWait = originalNoWait })

	startVecuAPI8443Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/project/api/v1/vecu/my-vecu", r.URL.Path)
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "start failed"}))
	}))

	err := startCmd.RunE(startCmd, []string{"my-vecu"})

	require.EqualError(t, err, "start failed")
}

func TestStartCommandRunENoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	originalNoWait := startNoWait
	startNoWait = true
	t.Cleanup(func() { startNoWait = originalNoWait })

	startVecuAPI8443Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/project/api/v1/vecu/my-vecu", r.URL.Path)
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "my-vecu",
			"statusCode":  http.StatusAccepted,
		}))
	}))

	err := startCmd.RunE(startCmd, []string{"my-vecu"})

	require.NoError(t, err)
}

func TestStopCommandRunEArgumentValidation(t *testing.T) {
	err := stopCmd.RunE(stopCmd, []string{})
	require.EqualError(t, err, "expected at least one argument, got 0")
}

func TestIdCommandRunEArgumentValidation(t *testing.T) {
	err := idCmd.RunE(idCmd, []string{})
	require.EqualError(t, err, "expected a mandatory parameter <vecuName>")
}

func TestVersionCommandRunEClientOnly(t *testing.T) {
	origClientOnly := clientonly
	defer func() { clientonly = origClientOnly }()

	clientonly = true
	output := captureStdout(t, func() {
		err := versionCmd.RunE(versionCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "Cli Version: unreleased")
	require.NotContains(t, output, "Backend Version:")
	require.NotContains(t, output, "VecuCreator Version:")

	err := error(nil)
	require.NoError(t, err)
}

func TestCoreCommandsRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	cases := []struct {
		name string
		run  func() error
	}{
		{name: "start", run: func() error { return startCmd.RunE(startCmd, []string{"my-vecu"}) }},
		{name: "stop", run: func() error { return stopCmd.RunE(stopCmd, []string{"my-vecu"}) }},
		{name: "id", run: func() error { return idCmd.RunE(idCmd, []string{"my-vecu"}) }},
		{name: "list", run: func() error { return listCmd.RunE(listCmd, []string{}) }},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.run()
			require.EqualError(t, err, config.ErrNotConfigured.Error())
		})
	}
}

func TestVersionCommandRunENoConfigShowsUnavailable(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	origClientOnly := clientonly
	defer func() { clientonly = origClientOnly }()

	clientonly = false
	output := captureStdout(t, func() {
		err := versionCmd.RunE(versionCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "Cli Version: unreleased")
	require.Contains(t, output, "Backend Version: unavailable (no project configured)")
	require.Contains(t, output, "VecuCreator Version: unavailable (no project configured)")

	err := error(nil)
	require.NoError(t, err)
}

func TestDeleteCommandRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	err := deleteCmd.RunE(deleteCmd, []string{"my-vecu"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestScheduleCommandRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	origTask := task
	origTime := scheduleTime
	defer func() {
		task = origTask
		scheduleTime = origTime
	}()

	task = "cancel"
	scheduleTime = ""

	err := scheduleCmd.RunE(scheduleCmd, []string{"my-vecu"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestCoreCommandsValidArgsFunctionWithAlreadyProvidedArg(t *testing.T) {
	cases := []struct {
		name string
		cmd  *cobra.Command
	}{
		{name: "start", cmd: startCmd},
		{name: "id", cmd: idCmd},
		{name: "schedule", cmd: scheduleCmd},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			completions, directive := c.cmd.ValidArgsFunction(c.cmd, []string{"already-present"}, "")
			require.Nil(t, completions)
			require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
		})
	}
}
