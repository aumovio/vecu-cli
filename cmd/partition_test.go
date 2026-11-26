/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPartitionCommandsMetadata(t *testing.T) {
	require.Equal(t, "partition", partitionCmd.Use)
	require.NotEmpty(t, partitionCmd.Short)

	require.Equal(t, "list <vecuName>", partitionListCmd.Use)
	require.Equal(t, "logs <vecuName> <partitionName>", partitionLogsCmd.Use)
	require.Equal(t, "exec <vecuName> <partitionName> -- <command>", partitionExecCmd.Use)
	require.Equal(t, "start <vecuName> <partitionName>", partitionStartCmd.Use)
	require.Equal(t, "stop <vecuName> <partitionName>", partitionStopCmd.Use)
	require.Equal(t, "restart <vecuName> <partitionName>", partitionRestartCmd.Use)
}

func TestPartitionCommandsWiring(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), partitionCmd)
	require.Contains(t, partitionCmd.Commands(), partitionListCmd)
	require.Contains(t, partitionCmd.Commands(), partitionLogsCmd)
	require.Contains(t, partitionCmd.Commands(), partitionExecCmd)
	require.Contains(t, partitionCmd.Commands(), partitionStartCmd)
	require.Contains(t, partitionCmd.Commands(), partitionStopCmd)
	require.Contains(t, partitionCmd.Commands(), partitionRestartCmd)
}

func TestPartitionCommandFlags(t *testing.T) {
	followFlag := partitionLogsCmd.Flags().Lookup("follow")
	require.NotNil(t, followFlag)
	require.Equal(t, "f", followFlag.Shorthand)

	interactiveFlag := partitionExecCmd.Flags().Lookup("interactive")
	require.NotNil(t, interactiveFlag)
	require.Equal(t, "i", interactiveFlag.Shorthand)

	startNoWait := partitionStartCmd.Flags().Lookup("no-wait")
	require.NotNil(t, startNoWait)
	require.Equal(t, "false", startNoWait.DefValue)

	stopNoWait := partitionStopCmd.Flags().Lookup("no-wait")
	require.NotNil(t, stopNoWait)
	require.Equal(t, "false", stopNoWait.DefValue)

	restartNoWait := partitionRestartCmd.Flags().Lookup("no-wait")
	require.NotNil(t, restartNoWait)
	require.Equal(t, "false", restartNoWait.DefValue)
}

func TestPrintPartitionList(t *testing.T) {
	var podState api.PODState
	require.NoError(t, podState.FromRUNNING(api.RUNNING{}))
	require.NoError(t, printPartitionList([]api.DevicePartition{{PartitionName: "linux", PartitionType: "licoos", K8sPodStatus: &podState}}))
}

func TestPartitionStartRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "invalid number of arguments, expected 2 but got 0"},
		{name: "one argument", args: []string{"vecu"}, wantErr: "invalid number of arguments, expected 2 but got 1"},
		{name: "three arguments", args: []string{"vecu", "part", "extra"}, wantErr: "invalid number of arguments, expected 2 but got 3"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := partitionStartCmd.RunE(partitionStartCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestPartitionStopRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "invalid number of arguments, expected 2 but got 0"},
		{name: "one argument", args: []string{"vecu"}, wantErr: "invalid number of arguments, expected 2 but got 1"},
		{name: "three arguments", args: []string{"vecu", "part", "extra"}, wantErr: "invalid number of arguments, expected 2 but got 3"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := partitionStopCmd.RunE(partitionStopCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestPartitionLogsRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "expected exactly two arguments, got 0"},
		{name: "one argument", args: []string{"vecu"}, wantErr: "expected exactly two arguments, got 1"},
		{name: "three arguments", args: []string{"vecu", "part", "extra"}, wantErr: "expected exactly two arguments, got 3"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := partitionLogsCmd.RunE(partitionLogsCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestPartitionLogsRunEGetVecuError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	startVecuAPI8443Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/project/api/v1/vecu/vecu-1", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vecu lookup failed"}))
	}))

	err := partitionLogsCmd.RunE(partitionLogsCmd, []string{"vecu-1", "linux"})

	require.EqualError(t, err, "vecu lookup failed")
}

func TestPartitionListRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "invalid number of arguments, expected 1 but got 0"},
		{name: "two arguments", args: []string{"vecu", "extra"}, wantErr: "invalid number of arguments, expected 1 but got 2"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := partitionListCmd.RunE(partitionListCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestPartitionCommandsRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	cases := []struct {
		name string
		run  func() error
	}{
		{name: "partition start", run: func() error { return partitionStartCmd.RunE(partitionStartCmd, []string{"vecu", "part"}) }},
		{name: "partition stop", run: func() error { return partitionStopCmd.RunE(partitionStopCmd, []string{"vecu", "part"}) }},
		{name: "partition restart", run: func() error { return partitionRestartCmd.RunE(partitionRestartCmd, []string{"vecu", "part"}) }},
		{name: "partition logs", run: func() error { return partitionLogsCmd.RunE(partitionLogsCmd, []string{"vecu", "part"}) }},
		{name: "partition list", run: func() error { return partitionListCmd.RunE(partitionListCmd, []string{"vecu"}) }},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.run()
			require.EqualError(t, err, config.ErrNotConfigured.Error())
		})
	}
}

func TestPartitionExecRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, partitionExecCmd.Flags().Parse([]string{"vecu", "part", "--", "command"}))
	t.Cleanup(func() { partitionExecCmd.Flags().Init("partition exec", pflag.ContinueOnError) })

	err := partitionExecCmd.RunE(partitionExecCmd, []string{"vecu", "part", "command"})

	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestPartitionExecRunEArgumentValidation(t *testing.T) {
	err := partitionExecCmd.RunE(partitionExecCmd, []string{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected exactly two arguments, got 0")

	err = partitionExecCmd.RunE(partitionExecCmd, []string{"vecu", "part", "cmd"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected exactly two arguments, got 3")
}

func TestPartitionCommandsValidArgsFunctionCompletions(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	completions, directive := partitionLogsCmd.ValidArgsFunction(partitionLogsCmd, []string{}, "vec")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionLogsCmd.ValidArgsFunction(partitionLogsCmd, []string{"vecu"}, "part")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionExecCmd.ValidArgsFunction(partitionExecCmd, []string{}, "vec")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionExecCmd.ValidArgsFunction(partitionExecCmd, []string{"vecu"}, "part")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionStartCmd.ValidArgsFunction(partitionStartCmd, []string{"vecu", "part"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionStopCmd.ValidArgsFunction(partitionStopCmd, []string{"vecu", "part"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionRestartCmd.ValidArgsFunction(partitionRestartCmd, []string{"vecu", "part"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionLogsCmd.ValidArgsFunction(partitionLogsCmd, []string{"vecu", "part"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionExecCmd.ValidArgsFunction(partitionExecCmd, []string{"vecu", "part"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestPartitionStartRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error {
		return assertErr("usage failed")
	})

	err := partitionStartCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestPartitionStartRunEApiClientCreationError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject("http://127.0.0.1/project/api")}))

	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache("http://127.0.0.1/project/api", &api.ServiceInfoResponse{
		AuthType:    &authType,
		CliClientId: &clientID,
		KeycloakUrl: &emptyKeycloak,
		Scope:       &scope,
	}))

	err := partitionStartCmd.RunE(partitionStartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestPartitionStartRunEPartitionNotFound(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := startPartitionNoWait
	t.Cleanup(func() { startPartitionNoWait = origNoWait })
	startPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"vecuId":      "id-1",
			"state":       map[string]any{"ui": "Active"},
			"devicePartitions": []map[string]any{
				{"partitionName": "android", "partitionType": "android"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStartCmd.RunE(partitionStartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "partition linux not found in vECU vecu-1")
}

func TestPartitionStartRunENoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := startPartitionNoWait
	t.Cleanup(func() { startPartitionNoWait = origNoWait })
	startPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"vecuId":      "id-1",
			"state":       map[string]any{"ui": "Active"},
			"devicePartitions": []map[string]any{
				{"partitionName": "linux", "partitionType": "licoos"},
			},
		}))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStartCmd.RunE(partitionStartCmd, []string{"vecu-1", "linux"})
	require.NoError(t, err)
}

func TestPartitionStartRunEStartPartitionError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := startPartitionNoWait
	t.Cleanup(func() { startPartitionNoWait = origNoWait })
	startPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName":      "vecu-1",
			"vecuId":           "id-1",
			"state":            map[string]any{"ui": "Active"},
			"devicePartitions": []map[string]any{{"partitionName": "linux", "partitionType": "licoos"}},
		}))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "start failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStartCmd.RunE(partitionStartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "start failed")
}

func TestPartitionStartRunEGetVecuPartitionsError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := startPartitionNoWait
	t.Cleanup(func() { startPartitionNoWait = origNoWait })
	startPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vecu lookup failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStartCmd.RunE(partitionStartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "vecu lookup failed")
}

func TestPartitionStartRunEWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := startPartitionNoWait
	t.Cleanup(func() { startPartitionNoWait = origNoWait })
	startPartitionNoWait = false

	var getCount int32
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		c := atomic.AddInt32(&getCount, 1)
		if c <= 2 {
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"displayName":      "vecu-1",
				"vecuId":           "id-1",
				"state":            map[string]any{"ui": "Active"},
				"devicePartitions": []map[string]any{{"partitionName": "linux", "partitionType": "licoos"}},
			}))
			return
		}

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
			},
		}
		require.NoError(t, json.NewEncoder(w).Encode(status))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStartCmd.RunE(partitionStartCmd, []string{"vecu-1", "linux"})
	require.NoError(t, err)
}

func TestPartitionStartRunEWaitPartitionPollError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := startPartitionNoWait
	t.Cleanup(func() { startPartitionNoWait = origNoWait })
	startPartitionNoWait = false

	var getCount int32
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")

		c := atomic.AddInt32(&getCount, 1)
		if c <= 2 {
			w.WriteHeader(http.StatusOK)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"displayName":      "vecu-1",
				"vecuId":           "id-1",
				"state":            map[string]any{"ui": "Active"},
				"devicePartitions": []map[string]any{{"partitionName": "linux", "partitionType": "licoos"}},
			}))
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "poll failed"}))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStartCmd.RunE(partitionStartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "poll failed")
}

func TestPartitionStartRunEWaitPartitionStatePollErrorBranch(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := startPartitionNoWait
	t.Cleanup(func() { startPartitionNoWait = origNoWait })
	startPartitionNoWait = false

	var getCount int32
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		c := atomic.AddInt32(&getCount, 1)
		if c == 1 {
			w.WriteHeader(http.StatusOK)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"displayName":      "vecu-1",
				"vecuId":           "id-1",
				"state":            map[string]any{"ui": "Active"},
				"devicePartitions": []map[string]any{{"partitionName": "linux", "partitionType": "licoos"}},
			}))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "partition poll failed"}))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStartCmd.RunE(partitionStartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "partition poll failed")
}

func TestPartitionStartRunEWaitVecuStatePollErrorBranch(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := startPartitionNoWait
	t.Cleanup(func() { startPartitionNoWait = origNoWait })
	startPartitionNoWait = false

	var getCount int32
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		c := atomic.AddInt32(&getCount, 1)
		if c <= 2 {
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
				},
			}
			require.NoError(t, json.NewEncoder(w).Encode(status))
			return
		}

		status := map[string]any{
			"displayName":      "vecu-1",
			"vecuId":           "id-1",
			"state":            map[string]any{"ui": "Broken"},
			"devicePartitions": []map[string]any{{"partitionName": "linux", "partitionType": "licoos", "k8sPodStatus": map[string]any{"ui": "Running"}}},
		}
		require.NoError(t, json.NewEncoder(w).Encode(status))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStartCmd.RunE(partitionStartCmd, []string{"vecu-1", "linux"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "unknown discriminator value: Broken")
}

func TestPartitionStartValidArgsFunctionBranches(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	completions, directive := partitionStartCmd.ValidArgsFunction(partitionStartCmd, []string{}, "vec")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionStartCmd.ValidArgsFunction(partitionStartCmd, []string{"vecu-1"}, "par")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestPartitionRestartRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "invalid number of arguments, expected 2 but got 0"},
		{name: "one argument", args: []string{"vecu"}, wantErr: "invalid number of arguments, expected 2 but got 1"},
		{name: "three arguments", args: []string{"vecu", "part", "extra"}, wantErr: "invalid number of arguments, expected 2 but got 3"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := partitionRestartCmd.RunE(partitionRestartCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestPartitionRestartRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error {
		return assertErr("usage failed")
	})

	err := partitionRestartCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestPartitionRestartRunEApiClientCreationError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject("http://127.0.0.1/project/api")}))

	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache("http://127.0.0.1/project/api", &api.ServiceInfoResponse{
		AuthType:    &authType,
		CliClientId: &clientID,
		KeycloakUrl: &emptyKeycloak,
		Scope:       &scope,
	}))

	err := partitionRestartCmd.RunE(partitionRestartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestPartitionRestartRunEPartitionNotFound(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := restartPartitionNoWait
	t.Cleanup(func() { restartPartitionNoWait = origNoWait })
	restartPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"vecuId":      "id-1",
			"state":       map[string]any{"ui": "Active"},
			"devicePartitions": []map[string]any{
				{"partitionName": "android", "partitionType": "android"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionRestartCmd.RunE(partitionRestartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "partition linux not found in vECU vecu-1")
}

func TestPartitionRestartRunENoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := restartPartitionNoWait
	t.Cleanup(func() { restartPartitionNoWait = origNoWait })
	restartPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"vecuId":      "id-1",
			"state":       map[string]any{"ui": "Active"},
			"devicePartitions": []map[string]any{
				{"partitionName": "linux", "partitionType": "licoos"},
			},
		}))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionRestartCmd.RunE(partitionRestartCmd, []string{"vecu-1", "linux"})
	require.NoError(t, err)
}

func TestPartitionRestartRunERestartPartitionError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := restartPartitionNoWait
	t.Cleanup(func() { restartPartitionNoWait = origNoWait })
	restartPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName":      "vecu-1",
			"vecuId":           "id-1",
			"state":            map[string]any{"ui": "Active"},
			"devicePartitions": []map[string]any{{"partitionName": "linux", "partitionType": "licoos"}},
		}))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "restart failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionRestartCmd.RunE(partitionRestartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "restart failed")
}

func TestPartitionRestartRunEGetVecuPartitionsError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := restartPartitionNoWait
	t.Cleanup(func() { restartPartitionNoWait = origNoWait })
	restartPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vecu lookup failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionRestartCmd.RunE(partitionRestartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "vecu lookup failed")
}

func TestPartitionRestartRunEWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := restartPartitionNoWait
	t.Cleanup(func() { restartPartitionNoWait = origNoWait })
	restartPartitionNoWait = false

	var getCount int32
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		c := atomic.AddInt32(&getCount, 1)
		if c <= 2 {
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"displayName":      "vecu-1",
				"vecuId":           "id-1",
				"state":            map[string]any{"ui": "Active"},
				"devicePartitions": []map[string]any{{"partitionName": "linux", "partitionType": "licoos"}},
			}))
			return
		}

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
			},
		}
		require.NoError(t, json.NewEncoder(w).Encode(status))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionRestartCmd.RunE(partitionRestartCmd, []string{"vecu-1", "linux"})
	require.NoError(t, err)
}

func TestPartitionRestartRunEWaitPartitionPollError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := restartPartitionNoWait
	t.Cleanup(func() { restartPartitionNoWait = origNoWait })
	restartPartitionNoWait = false

	var getCount int32
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")

		c := atomic.AddInt32(&getCount, 1)
		if c <= 2 {
			w.WriteHeader(http.StatusOK)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"displayName":      "vecu-1",
				"vecuId":           "id-1",
				"state":            map[string]any{"ui": "Active"},
				"devicePartitions": []map[string]any{{"partitionName": "linux", "partitionType": "licoos"}},
			}))
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "poll failed"}))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionRestartCmd.RunE(partitionRestartCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "poll failed")
}

func TestPartitionRestartValidArgsFunctionBranches(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	completions, directive := partitionRestartCmd.ValidArgsFunction(partitionRestartCmd, []string{}, "vec")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionRestartCmd.ValidArgsFunction(partitionRestartCmd, []string{"vecu-1"}, "par")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

type staticErr string

func (e staticErr) Error() string { return string(e) }

func assertErr(msg string) error { return staticErr(msg) }
