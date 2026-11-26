/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	apimock "github.com/aumovio/vecu-cli/mocks/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// startServerOn8443 starts an httptest server on port 8443.
// Skips the test if the port is unavailable.
func startServerOn8443(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	ts := httptest.NewUnstartedServer(handler)
	l, err := net.Listen("tcp", "127.0.0.1:8443")
	if err != nil {
		t.Skip("port 8443 not available")
	}
	ts.Listener = l
	ts.Start()
	t.Cleanup(ts.Close)
	return ts
}

func TestFetchServiceInfo(t *testing.T) {
	authType := api.VSDVKEYCLOAK

	cases := []struct {
		name       string
		serverUrl  string
		statusCode int
		serverResp *api.ServiceInfoResponse
		wantErr    string
	}{
		{
			name:       "success with valid response",
			serverUrl:  "http://127.0.0.1/testproject/api",
			statusCode: http.StatusOK,
			serverResp: &api.ServiceInfoResponse{
				AuthType:    &authType,
				KeycloakUrl: StrPtr(testKeycloakUrl),
				CliClientId: StrPtr(testCliClientId),
				Scope:       StrPtr(testScope),
			},
		},
		{
			name:      "invalid server URL",
			serverUrl: "://invalid",
			wantErr:   "missing protocol scheme",
		},
		{
			name:      "URL without project ID",
			serverUrl: "http://127.0.0.1/api",
			wantErr:   "not valid",
		},
		{
			name:      "server unreachable",
			serverUrl: "http://127.0.0.1:19999/testproject/api",
			wantErr:   "url is incorrect or server is down",
		},
		{
			name:       "server returns non-200 status",
			serverUrl:  "http://127.0.0.1/testproject/api",
			statusCode: http.StatusInternalServerError,
			wantErr:    "fetching serviceinfo failed: status=500",
		},
		{
			name:       "response missing auth_type",
			serverUrl:  "http://127.0.0.1/testproject/api",
			statusCode: http.StatusOK,
			serverResp: &api.ServiceInfoResponse{
				KeycloakUrl: StrPtr(testKeycloakUrl),
				CliClientId: StrPtr(testCliClientId),
				Scope:       StrPtr(testScope),
			},
			wantErr: "auth_type is missing in authentication info",
		},
		{
			name:       "response missing keycloak_url",
			serverUrl:  "http://127.0.0.1/testproject/api",
			statusCode: http.StatusOK,
			serverResp: &api.ServiceInfoResponse{
				AuthType:    &authType,
				CliClientId: StrPtr(testCliClientId),
				Scope:       StrPtr(testScope),
			},
			wantErr: "keycloak_url is missing in authentication info",
		},
		{
			name:       "response missing cli_client_id",
			serverUrl:  "http://127.0.0.1/testproject/api",
			statusCode: http.StatusOK,
			serverResp: &api.ServiceInfoResponse{
				AuthType:    &authType,
				KeycloakUrl: StrPtr(testKeycloakUrl),
				Scope:       StrPtr(testScope),
			},
			wantErr: "cli_client_id is missing in authentication info",
		},
		{
			name:       "response missing scope",
			serverUrl:  "http://127.0.0.1/testproject/api",
			statusCode: http.StatusOK,
			serverResp: &api.ServiceInfoResponse{
				AuthType:    &authType,
				KeycloakUrl: StrPtr(testKeycloakUrl),
				CliClientId: StrPtr(testCliClientId),
			},
			wantErr: "scope is missing in authentication info",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.statusCode != 0 {
				startServerOn8443(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if c.serverResp != nil {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(c.statusCode)
						_ = json.NewEncoder(w).Encode(c.serverResp)
					} else {
						w.WriteHeader(c.statusCode)
					}
				}))
			}

			result, err := FetchServiceInfo(c.serverUrl, DummyBearerToken)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, result)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, *c.serverResp.KeycloakUrl, *result.KeycloakUrl)
			assert.Equal(t, *c.serverResp.CliClientId, *result.CliClientId)
			assert.Equal(t, *c.serverResp.Scope, *result.Scope)
		})
	}
}

func TestApiClient_GetV1Versioninfo(t *testing.T) {
	cases := []struct {
		name                string
		resp                api.GetV1VersioninfoResponse
		mockErr             error
		wantErr             string
		expectedVersionInfo *api.VersionInfoResponse
	}{
		{
			name: "statuscode 200",
			resp: api.GetV1VersioninfoResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VersionInfoResponse{
					Backendversion:     StrPtr("1.0.0-backend-testversion"),
					Vecucreatorversion: StrPtr("1.0.0-vecucreator-testversion"),
				},
			},
			wantErr: "",
			expectedVersionInfo: &api.VersionInfoResponse{
				Backendversion:     StrPtr("1.0.0-backend-testversion"),
				Vecucreatorversion: StrPtr("1.0.0-vecucreator-testversion"),
			},
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VersioninfoResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VersioninfoResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
		},
		{
			name: "unexpected status code",
			resp: api.GetV1VersioninfoResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.
					EXPECT().
					GetV1VersioninfoWithResponse(
						mock.Anything,
					).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VersioninfoWithResponse(
						mock.Anything,
					).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetV1Versioninfo(context.Background())
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Nil(t, result)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, c.expectedVersionInfo.Backendversion, result.Backendversion)
				assert.Equal(t, c.expectedVersionInfo.Vecucreatorversion, result.Vecucreatorversion)
			}
			mockClient.AssertExpectations(t)
		})
	}
}
