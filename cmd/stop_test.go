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

func TestStopCommandRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := stopCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestStopCommandRunEApiClientCreationError(t *testing.T) {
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

	err := stopCmd.RunE(stopCmd, []string{"vecu-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestStopCommandRunESingleNoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopNoWait
	t.Cleanup(func() { stopNoWait = orig })
	stopNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "stop", r.URL.Query().Get("cmd"))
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

	err := stopCmd.RunE(stopCmd, []string{"vecu-1"})
	require.NoError(t, err)
}

func TestStopCommandRunESingleWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopNoWait
	t.Cleanup(func() { stopNoWait = orig })
	stopNoWait = false

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPut:
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"displayName": "vecu-1",
				"message":     "accepted",
				"statusCode":  http.StatusAccepted,
				"vecuId":      "id-1",
			}))
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			var vecuState api.VECUState
			require.NoError(t, vecuState.FromINACTIVE(api.INACTIVE{}))
			require.NoError(t, json.NewEncoder(w).Encode(api.VECUStatusResponse{
				DisplayName: "vecu-1",
				VecuId:      "id-1",
				State:       vecuState,
			}))
		}
	})
	startVecuAPI8443Server(t, mux)

	err := stopCmd.RunE(stopCmd, []string{"vecu-1"})
	require.NoError(t, err)
}

func TestStopCommandRunESingleStopVecuError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopNoWait
	t.Cleanup(func() { stopNoWait = orig })
	stopNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "stop failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := stopCmd.RunE(stopCmd, []string{"vecu-1"})
	require.EqualError(t, err, "stop failed")
}

func TestStopCommandRunESingleWaitPollError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopNoWait
	t.Cleanup(func() { stopNoWait = orig })
	stopNoWait = false

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPut:
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"displayName": "vecu-1",
				"message":     "accepted",
				"statusCode":  http.StatusAccepted,
				"vecuId":      "id-1",
			}))
		case http.MethodGet:
			w.WriteHeader(http.StatusInternalServerError)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "poll failed"}))
		}
	})
	startVecuAPI8443Server(t, mux)

	err := stopCmd.RunE(stopCmd, []string{"vecu-1"})
	require.EqualError(t, err, "poll failed")
}

func TestStopCommandRunEMultipleNoWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopNoWait
	t.Cleanup(func() { stopNoWait = orig })
	stopNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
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
	mux.HandleFunc("/project/api/v1/vecu/vecu-2", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-2",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-2",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := stopCmd.RunE(stopCmd, []string{"vecu-1", "vecu-2"})
	require.NoError(t, err)
}

func TestStopCommandRunEMultiplePartialError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := stopNoWait
	t.Cleanup(func() { stopNoWait = orig })
	stopNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "stop failed for vecu-1"}))
	})
	mux.HandleFunc("/project/api/v1/vecu/vecu-2", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-2",
			"message":     "accepted",
			"statusCode":  http.StatusAccepted,
			"vecuId":      "id-2",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := stopCmd.RunE(stopCmd, []string{"vecu-1", "vecu-2"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "vecu-1")
}

func TestStopCommandValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := stopCmd.ValidArgsFunction(stopCmd, []string{}, "ve")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
