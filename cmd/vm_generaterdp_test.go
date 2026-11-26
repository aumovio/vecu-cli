/*
Copyright 2025 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestVmGenerateRdpRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := varVmGenerateRdpCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmGenerateRdpRunEApiClientCreationError(t *testing.T) {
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

	err := varVmGenerateRdpCmd.RunE(varVmGenerateRdpCmd, []string{"vm-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmGenerateRdpRunESuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	// Change to temp dir so RDP file is written there
	origDir, err := os.Getwd()
	require.NoError(t, err)
	tmpDir := t.TempDir()
	require.NoError(t, os.Chdir(tmpDir))
	t.Cleanup(func() { require.NoError(t, os.Chdir(origDir)) })

	vmID := "i-123"
	ip := "10.0.0.1"
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "admin", "vmType": "win", "vmVersion": "v1", "connectionUrl": "",
		}}))
	})
	mux.HandleFunc("/project/api/v1/vm/"+vmID, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "admin", "vmType": "win", "vmVersion": "v1", "connectionUrl": "", "ipAddress": ip,
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := varVmGenerateRdpCmd.RunE(varVmGenerateRdpCmd, []string{"vm-1"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "RDP file")
	require.Contains(t, output, "connect-vm-1.rdp")

	// Verify file was written
	content, err := os.ReadFile("connect-vm-1.rdp")
	require.NoError(t, err)
	require.Contains(t, string(content), "full address:s:10.0.0.1")
	require.Contains(t, string(content), "username:s:admin")
}

func TestVmGenerateRdpRunECanGenerateRdpFalse(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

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
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"name": "vm-1", "vmId": vmID, "status": "running", "statusDetails": "", "username": "u", "vmType": "win", "vmVersion": "v1", "connectionUrl": "", "canGenerateRdp": false,
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := varVmGenerateRdpCmd.RunE(varVmGenerateRdpCmd, []string{"vm-1"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "RDP file generation is not allowed")
}

func TestVmGenerateRdpRunEGetVmInfoError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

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
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vm info failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := varVmGenerateRdpCmd.RunE(varVmGenerateRdpCmd, []string{"vm-1"})
	require.EqualError(t, err, "vm info failed")
}
