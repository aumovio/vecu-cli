/*
Copyright 2025 AUMOVIO. All rights reserved.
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
	"github.com/stretchr/testify/require"
)

func TestPartitionStopRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := partitionStopCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestPartitionStopRunEApiClientCreationError(t *testing.T) {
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

	err := partitionStopCmd.RunE(partitionStopCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestPartitionStopRunEPartitionNotFound(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := stopPartitionNoWait
	t.Cleanup(func() { stopPartitionNoWait = origNoWait })
	stopPartitionNoWait = true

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

	err := partitionStopCmd.RunE(partitionStopCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "partition linux not found in vECU vecu-1")
}

func TestPartitionStopRunENoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := stopPartitionNoWait
	t.Cleanup(func() { stopPartitionNoWait = origNoWait })
	stopPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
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
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1", "message": "accepted", "statusCode": http.StatusAccepted, "vecuId": "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStopCmd.RunE(partitionStopCmd, []string{"vecu-1", "linux"})
	require.NoError(t, err)
}

func TestPartitionStopRunEStopPartitionError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := stopPartitionNoWait
	t.Cleanup(func() { stopPartitionNoWait = origNoWait })
	stopPartitionNoWait = true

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
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "stop failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStopCmd.RunE(partitionStopCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "stop failed")
}

func TestPartitionStopRunEGetVecuPartitionsError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := stopPartitionNoWait
	t.Cleanup(func() { stopPartitionNoWait = origNoWait })
	stopPartitionNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vecu lookup failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStopCmd.RunE(partitionStopCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "vecu lookup failed")
}

func TestPartitionStopRunEWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := stopPartitionNoWait
	t.Cleanup(func() { stopPartitionNoWait = origNoWait })
	stopPartitionNoWait = false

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
		require.NoError(t, podState.FromSUCCEEDED(api.SUCCEEDED{}))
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
			"displayName": "vecu-1", "message": "accepted", "statusCode": http.StatusAccepted, "vecuId": "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStopCmd.RunE(partitionStopCmd, []string{"vecu-1", "linux"})
	require.NoError(t, err)
}

func TestPartitionStopRunEWaitPollError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	origNoWait := stopPartitionNoWait
	t.Cleanup(func() { stopPartitionNoWait = origNoWait })
	stopPartitionNoWait = false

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
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "poll failed"}))
	})
	mux.HandleFunc("/project/api/v1/vecu/id-1/linux", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1", "message": "accepted", "statusCode": http.StatusAccepted, "vecuId": "id-1",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := partitionStopCmd.RunE(partitionStopCmd, []string{"vecu-1", "linux"})
	require.EqualError(t, err, "poll failed")
}

func TestPartitionStopValidArgsFunctionBranches(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	completions, directive := partitionStopCmd.ValidArgsFunction(partitionStopCmd, []string{}, "vec")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionStopCmd.ValidArgsFunction(partitionStopCmd, []string{"vecu-1"}, "par")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
