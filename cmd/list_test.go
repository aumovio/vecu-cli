/*
Copyright 2025 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/stretchr/testify/require"
)

func TestListCommandRunEApiClientCreationError(t *testing.T) {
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

	err := listCmd.RunE(listCmd, []string{})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestListCommandRunESuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	now := time.Now().UTC()
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		var vecuState api.VECUState
		require.NoError(t, vecuState.FromACTIVE(api.ACTIVE{}))
		cfgName := "cfg"
		cfgVersion := "1.0.0"
		require.NoError(t, json.NewEncoder(w).Encode([]api.VECUStatusResponse{
			{
				DisplayName: "vecu-1",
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
				CreatedAt: &now,
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := listCmd.RunE(listCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "vecu-1")
	require.Contains(t, output, "cfg")
}

func TestListCommandRunEGetListVecusError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "list failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := listCmd.RunE(listCmd, []string{})
	require.EqualError(t, err, "list failed")
}
