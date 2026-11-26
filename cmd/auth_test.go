/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/pkg/apis/clientauthentication/v1beta1"
)

func TestAuthCommandMetadata(t *testing.T) {
	require.Equal(t, "auth", authCmd.Use)
	require.Equal(t, "Authentication subcommands", authCmd.Short)
	require.Equal(t, "Authentication subcommands.", authCmd.Long)
}

func TestAuthCommandIsAddedToRoot(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), authCmd)
}

func TestAuthCommandSubcommands(t *testing.T) {
	require.Contains(t, authCmd.Commands(), getTokenCmd)
	require.Contains(t, authCmd.Commands(), authloginCmd)
}

func TestGetTokenCommandMetadata(t *testing.T) {
	require.Equal(t, "get-token", getTokenCmd.Use)
	require.Equal(t, "Retrieve a Kubernetes authentication token", getTokenCmd.Short)
	require.True(t, strings.Contains(getTokenCmd.Long, "Acts as an authentication plugin for Kubernetes."))
	require.True(t, strings.Contains(getTokenCmd.Long, "command: vecu"))
}

func TestGetTokenCommandIsWiredToAuth(t *testing.T) {
	require.Contains(t, authCmd.Commands(), getTokenCmd)
}

func TestAuthLoginCommandMetadata(t *testing.T) {
	require.Equal(t, "login", authloginCmd.Use)
	require.Equal(t, "Authenticate via browser to retrieve token", authloginCmd.Short)
	require.Equal(t, "Initiates authentication for the current project, typically by opening a browser window, to retrieve a refresh token for secure access.", authloginCmd.Long)
}

func TestAuthLoginCommandIsWiredToAuth(t *testing.T) {
	require.Contains(t, authCmd.Commands(), authloginCmd)
}

func TestAuthLoginNoBrowserFlag(t *testing.T) {
	flag := authloginCmd.Flags().Lookup("no-browser")
	require.NotNil(t, flag)
	require.Equal(t, "false", flag.DefValue)
	require.Equal(t, "do not open browser for login", flag.Usage)
}

func TestAuthLoginRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := authloginCmd.RunE(authloginCmd, []string{})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestAuthLoginRunEServiceInfoError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, config.SaveConfig(&config.Config{
		CurrentProject: config.NewVecuProject("not-a-valid-server-url"),
	}))

	err := authloginCmd.RunE(authloginCmd, []string{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "server url not-a-valid-server-url not valid")
}

func TestAuthLoginRunEAuthClientError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	serverURL := "http://127.0.0.1/project/api"
	require.NoError(t, config.SaveConfig(&config.Config{
		CurrentProject: config.NewVecuProject(serverURL),
	}))

	startVecuAPI8443Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/project/api/v1/serviceinfo", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"auth_type":     "VSDV_KEYCLOAK",
			"cli_client_id": "vecu-cli",
			"keycloak_url":  "http://127.0.0.1:1",
			"scope":         "openid",
		}))
	}))

	err := authloginCmd.RunE(authloginCmd, []string{})

	require.Error(t, err)
}

func TestGetTokenRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := getTokenCmd.RunE(getTokenCmd, []string{})
	require.Error(t, err)
}

func TestGetTokenRunESuccessFromCache(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	expires := v1.NewTime(time.Now().UTC().Add(8 * time.Hour))
	err := config.CacheSave("exec_credential", v1beta1.ExecCredential{
		TypeMeta: v1.TypeMeta{
			Kind:       "ExecCredential",
			APIVersion: "client.authentication.k8s.io/v1beta1",
		},
		Status: &v1beta1.ExecCredentialStatus{
			Token:               "cached-token",
			ExpirationTimestamp: &expires,
		},
	})
	require.NoError(t, err)

	originalStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	t.Cleanup(func() {
		os.Stdout = originalStdout
	})

	err = getTokenCmd.RunE(getTokenCmd, []string{})
	require.NoError(t, err)
	require.NoError(t, w.Close())

	output, err := io.ReadAll(r)
	require.NoError(t, err)
	require.Contains(t, string(output), "cached-token")
	require.Contains(t, string(output), "\"status\"")
	require.Contains(t, string(output), "\"expirationTimestamp\"")
}
