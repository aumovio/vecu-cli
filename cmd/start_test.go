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

func TestStartCommandRunEUsageErrorDedicated(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := startCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestStartCommandRunEApiClientCreationErrorDedicated(t *testing.T) {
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

	err := startCmd.RunE(startCmd, []string{"vecu-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestStartCommandRunENoWaitSuccessDedicated(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startNoWait
	t.Cleanup(func() { startNoWait = orig })
	startNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "start", r.URL.Query().Get("cmd"))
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

	err := startCmd.RunE(startCmd, []string{"vecu-1"})
	require.NoError(t, err)
}

func TestStartCommandRunEStartVecuError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startNoWait
	t.Cleanup(func() { startNoWait = orig })
	startNoWait = true

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "start failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := startCmd.RunE(startCmd, []string{"vecu-1"})
	require.EqualError(t, err, "start failed")
}

func TestStartCommandRunEWaitPollError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startNoWait
	t.Cleanup(func() { startNoWait = orig })
	startNoWait = false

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

	err := startCmd.RunE(startCmd, []string{"vecu-1"})
	require.EqualError(t, err, "poll failed")
}

func TestStartCommandRunEWaitSuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startNoWait
	t.Cleanup(func() { startNoWait = orig })
	startNoWait = false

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
			require.NoError(t, vecuState.FromACTIVE(api.ACTIVE{}))
			require.NoError(t, json.NewEncoder(w).Encode(api.VECUStatusResponse{
				DisplayName: "vecu-1",
				VecuId:      "id-1",
				State:       vecuState,
			}))
		}
	})
	startVecuAPI8443Server(t, mux)

	err := startCmd.RunE(startCmd, []string{"vecu-1"})
	require.NoError(t, err)
}

func TestStartCommandRunEWaitGetEstimatedStopError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	orig := startNoWait
	t.Cleanup(func() { startNoWait = orig })
	startNoWait = false

	callCount := 0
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
			callCount++
			if callCount == 1 {
				var vecuState api.VECUState
				require.NoError(t, vecuState.FromACTIVE(api.ACTIVE{}))
				w.WriteHeader(http.StatusOK)
				require.NoError(t, json.NewEncoder(w).Encode(api.VECUStatusResponse{
					DisplayName: "vecu-1",
					VecuId:      "id-1",
					State:       vecuState,
				}))
			} else {
				w.WriteHeader(http.StatusInternalServerError)
				require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "estimated stop error"}))
			}
		}
	})
	startVecuAPI8443Server(t, mux)

	err := startCmd.RunE(startCmd, []string{"vecu-1"})
	require.EqualError(t, err, "estimated stop error")
}

func TestStartCommandValidArgsFunctionNoConfigDedicated(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := startCmd.ValidArgsFunction(startCmd, []string{}, "ve")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
