/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/authclient"
	"github.com/aumovio/vecu-cli/internal/config"
	mockapi "github.com/aumovio/vecu-cli/mocks/api"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/mock"

	"github.com/stretchr/testify/require"
)

func TestDeleteCommandMetadata(t *testing.T) {
	require.Equal(t, "delete <vecuName>...", deleteCmd.Use)
	require.Equal(t, "Delete one or more vECUs by name", deleteCmd.Short)
	require.Equal(t, "Deletes one or more vECUs identified by their names.", deleteCmd.Long)
}

func TestDeleteCommandIsWiredToRoot(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), deleteCmd)
}

func TestDeleteCommandFlags(t *testing.T) {
	noWaitFlag := deleteCmd.Flags().Lookup("no-wait")
	require.NotNil(t, noWaitFlag)
	require.Equal(t, "false", noWaitFlag.DefValue)
	require.Equal(t, "Do not wait for vecu deletion to be complete", noWaitFlag.Usage)

	forceFlag := deleteCmd.Flags().Lookup("force")
	require.NotNil(t, forceFlag)
	require.Equal(t, "f", forceFlag.Shorthand)
	require.Equal(t, "false", forceFlag.DefValue)
	require.Equal(t, "Force deletion of given vecu", forceFlag.Usage)
}

func TestDeleteCommandRunEArgumentValidation(t *testing.T) {
	err := deleteCmd.RunE(deleteCmd, []string{})
	require.EqualError(t, err, "expected a mandatory parameter <vecuName>")
}

func TestDeleteCommandRunEArgumentValidationUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error {
		return errors.New("usage failed")
	})

	err := deleteCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestPollForVecuDeletionSuccess(t *testing.T) {
	m := &mockapi.MockClientWithResponsesInterface{}
	m.On("GetV1VecuVecuIdOrNameWithResponse", mock.Anything, "vecu-1").Return(
		&api.GetV1VecuVecuIdOrNameResponse{
			HTTPResponse: &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found"},
		},
		nil,
	).Once()

	err := pollForVecuDeletion(context.Background(), apiclient.ApiClient{Api: m}, "vecu-1")
	require.NoError(t, err)
	m.AssertExpectations(t)
}

func TestPollForVecuDeletionError(t *testing.T) {
	m := &mockapi.MockClientWithResponsesInterface{}
	m.On("GetV1VecuVecuIdOrNameWithResponse", mock.Anything, "vecu-1").Return(
		(*api.GetV1VecuVecuIdOrNameResponse)(nil),
		errors.New("poll failed"),
	).Once()

	err := pollForVecuDeletion(context.Background(), apiclient.ApiClient{Api: m}, "vecu-1")
	require.EqualError(t, err, "poll failed")
	m.AssertExpectations(t)
}

func TestDeleteCommandRunEForceDeleteMultipleUnsupported(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	originalForceDelete := forceDelete
	originalDeleteNoWait := deleteNoWait
	t.Cleanup(func() {
		forceDelete = originalForceDelete
		deleteNoWait = originalDeleteNoWait
	})

	forceDelete = true
	deleteNoWait = false

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1", "vecu-2"})
	require.EqualError(t, err, "force deletion of multiple vecus unsupported")
}

func TestDeleteCommandRunEApiClientCreationError(t *testing.T) {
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

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestDeleteCommandRunESingleNoWaitSuccess(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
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

	originalForceDelete := forceDelete
	originalDeleteNoWait := deleteNoWait
	t.Cleanup(func() {
		forceDelete = originalForceDelete
		deleteNoWait = originalDeleteNoWait
	})

	forceDelete = false
	deleteNoWait = true

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1"})
	require.NoError(t, err)
}

func TestDeleteCommandRunESingleWaitSuccess(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodDelete:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"displayName": "vecu-1",
				"message":     "accepted",
				"statusCode":  http.StatusAccepted,
				"vecuId":      "id-1",
			}))
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "not found"}))
		default:
			t.Fatalf("unexpected method: %s", r.Method)
		}
	})
	startVecuAPI8443Server(t, mux)

	originalForceDelete := forceDelete
	originalDeleteNoWait := deleteNoWait
	t.Cleanup(func() {
		forceDelete = originalForceDelete
		deleteNoWait = originalDeleteNoWait
	})

	forceDelete = false
	deleteNoWait = false

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1"})
	require.NoError(t, err)
}

func TestDeleteCommandRunEMultipleNoWaitSuccess(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"displayName": "vecu-1", "message": "accepted", "statusCode": http.StatusAccepted, "vecuId": "id-1"},
			{"displayName": "vecu-2", "message": "accepted", "statusCode": http.StatusAccepted, "vecuId": "id-2"},
		}))
	})
	startVecuAPI8443Server(t, mux)

	originalForceDelete := forceDelete
	originalDeleteNoWait := deleteNoWait
	t.Cleanup(func() {
		forceDelete = originalForceDelete
		deleteNoWait = originalDeleteNoWait
	})

	forceDelete = false
	deleteNoWait = true

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1", "vecu-2"})
	require.NoError(t, err)
}

func TestDeleteCommandRunEMultipleReturnsErrorForNonAcceptedStatuses(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"displayName": "vecu-1", "message": "invalid", "statusCode": http.StatusBadRequest, "vecuId": "id-1"},
		}))
	})
	startVecuAPI8443Server(t, mux)

	originalForceDelete := forceDelete
	originalDeleteNoWait := deleteNoWait
	t.Cleanup(func() {
		forceDelete = originalForceDelete
		deleteNoWait = originalDeleteNoWait
	})

	forceDelete = false
	deleteNoWait = false

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1", "vecu-2"})
	require.EqualError(t, err, "errors occurred during deletion")
}

func TestDeleteCommandRunEMultipleWaitPollError(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"displayName": "vecu-1", "message": "accepted", "statusCode": http.StatusAccepted, "vecuId": "id-1"},
		}))
	})
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "boom"}))
	})
	startVecuAPI8443Server(t, mux)

	originalForceDelete := forceDelete
	originalDeleteNoWait := deleteNoWait
	t.Cleanup(func() {
		forceDelete = originalForceDelete
		deleteNoWait = originalDeleteNoWait
	})

	forceDelete = false
	deleteNoWait = false

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1", "vecu-2"})
	require.EqualError(t, err, "errors occurred during deletion")
}

func TestDeleteCommandRunEMultipleBulkDeleteApiError(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "bulk failed"}))
	})
	startVecuAPI8443Server(t, mux)

	originalForceDelete := forceDelete
	originalDeleteNoWait := deleteNoWait
	t.Cleanup(func() {
		forceDelete = originalForceDelete
		deleteNoWait = originalDeleteNoWait
	})

	forceDelete = false
	deleteNoWait = false

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1", "vecu-2"})
	require.EqualError(t, err, "bulk failed")
}

func TestDeleteCommandRunESingleDeleteApiError(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "single failed"}))
	})
	startVecuAPI8443Server(t, mux)

	originalForceDelete := forceDelete
	originalDeleteNoWait := deleteNoWait
	t.Cleanup(func() {
		forceDelete = originalForceDelete
		deleteNoWait = originalDeleteNoWait
	})

	forceDelete = false
	deleteNoWait = false

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1"})
	require.EqualError(t, err, "single failed")
}

func TestDeleteCommandRunESingleWaitPollError(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodDelete:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"displayName": "vecu-1",
				"message":     "accepted",
				"statusCode":  http.StatusAccepted,
				"vecuId":      "id-1",
			}))
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "boom"}))
		default:
			t.Fatalf("unexpected method: %s", r.Method)
		}
	})
	startVecuAPI8443Server(t, mux)

	originalForceDelete := forceDelete
	originalDeleteNoWait := deleteNoWait
	t.Cleanup(func() {
		forceDelete = originalForceDelete
		deleteNoWait = originalDeleteNoWait
	})

	forceDelete = false
	deleteNoWait = false

	err := deleteCmd.RunE(deleteCmd, []string{"vecu-1"})
	require.EqualError(t, err, "failed to get vecu information: 500 Internal Server Error")
}

func TestDeleteCommandValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := deleteCmd.ValidArgsFunction(deleteCmd, []string{}, "ve")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func setupDeleteCommandConfigAndAuth(t *testing.T, serverURL string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())

	keycloakServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/.well-known/openid-configuration", r.URL.Path)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"device_authorization_endpoint": "http://127.0.0.1/device",
			"token_endpoint":                "http://127.0.0.1/token",
		}))
	}))
	t.Cleanup(keycloakServer.Close)

	cfg := &config.Config{CurrentProject: config.NewVecuProject(serverURL)}
	require.NoError(t, config.SaveConfig(cfg))

	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	serviceInfo := &api.ServiceInfoResponse{
		AuthType:    &authType,
		CliClientId: &clientID,
		KeycloakUrl: &keycloakServer.URL,
		Scope:       &scope,
	}
	require.NoError(t, apiclient.UpdateAuthInfoInCache(serverURL, serviceInfo))

	validToken := createJWTWithExp(t, time.Now().Add(1*time.Hour))
	tokens := authclient.TokenMap{
		keycloakServer.URL: {
			AccessToken:  validToken,
			RefreshToken: validToken,
		},
	}
	require.NoError(t, config.CacheSave("backend_token", tokens))
}

func startVecuAPI8443Server(t *testing.T, handler http.Handler) {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:8443")
	if err != nil {
		t.Skipf("cannot listen on 127.0.0.1:8443: %v", err)
	}

	server := httptest.NewUnstartedServer(handler)
	server.Listener = ln
	server.Start()
	t.Cleanup(server.Close)
}

func createJWTWithExp(t *testing.T, exp time.Time) string {
	t.Helper()

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": exp.Unix(),
	})
	signed, err := tok.SignedString([]byte("test-secret"))
	require.NoError(t, err)
	return signed
}
