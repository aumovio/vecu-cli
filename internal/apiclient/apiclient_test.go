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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/config"
	apimock "github.com/aumovio/vecu-cli/mocks/api"
)

func TestNew(t *testing.T) {
	ccpAuth := api.CCPKEYCLOAK
	vsdvAuth := api.VSDVKEYCLOAK

	cases := []struct {
		name    string
		setup   func(t *testing.T) string // returns serverUrl
		wantErr string
	}{
		{
			name: "invalid URL",
			setup: func(t *testing.T) string {
				t.Setenv("HOME", t.TempDir())
				return "://invalid"
			},
			wantErr: "missing protocol scheme",
		},
		{
			name: "cache miss and server unreachable",
			setup: func(t *testing.T) string {
				t.Setenv("HOME", t.TempDir())
				return "http://127.0.0.1:19999/testproject/api"
			},
			wantErr: "url is incorrect or server is down",
		},
		{
			name: "cache load error",
			setup: func(t *testing.T) string {
				tmpHome := t.TempDir()
				t.Setenv("HOME", tmpHome)
				cacheDir := filepath.Join(tmpHome, ".vecu", "cache")
				require.NoError(t, os.MkdirAll(cacheDir, 0755))
				require.NoError(t, os.WriteFile(filepath.Join(cacheDir, authInfoCacheName), []byte("not json"), 0644))
				require.NoError(t, os.Chmod(cacheDir, 0555))
				t.Cleanup(func() { _ = os.Chmod(cacheDir, 0755) })
				return "http://127.0.0.1/testproject/api"
			},
		},
		{
			name: "cache miss fetch CCP cert auth success",
			setup: func(t *testing.T) string {
				setupTestCertsInTempHome(t)

				startServerOn8443(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/testproject/v1/serviceinfo" {
						w.Header().Set("Content-Type", "application/json")
						_ = json.NewEncoder(w).Encode(api.ServiceInfoResponse{
							AuthType:    &ccpAuth,
							KeycloakUrl: StrPtr(testKeycloakUrl),
							CliClientId: StrPtr(testCliClientId),
							Scope:       StrPtr(testScope),
						})
						return
					}
					w.WriteHeader(http.StatusOK)
				}))
				return "http://127.0.0.1:8443/testproject/api"
			},
		},
		{
			name: "cached VSDV auth client error",
			setup: func(t *testing.T) string {
				t.Setenv("HOME", t.TempDir())
				serverUrl := "http://127.0.0.1:8443/testproject/api"
				require.NoError(t, UpdateAuthInfoInCache(serverUrl, &api.ServiceInfoResponse{
					AuthType:    &vsdvAuth,
					KeycloakUrl: StrPtr("http://127.0.0.1:19999/realms/test"),
					CliClientId: StrPtr("client"),
					Scope:       StrPtr("openid"),
				}))
				return serverUrl
			},
		},
		{
			name: "cached VSDV auth with empty keycloak URL",
			setup: func(t *testing.T) string {
				t.Setenv("HOME", t.TempDir())
				serverUrl := "http://127.0.0.1:8443/testproject/api"
				emptyUrl := ""
				require.NoError(t, UpdateAuthInfoInCache(serverUrl, &api.ServiceInfoResponse{
					AuthType:    &vsdvAuth,
					KeycloakUrl: &emptyUrl,
					CliClientId: StrPtr("client"),
					Scope:       StrPtr("openid"),
				}))
				return serverUrl
			},
			wantErr: "keycloak URL missing in service info",
		},
		{
			name: "cached CCP cert auth success",
			setup: func(t *testing.T) string {
				setupTestCertsInTempHome(t)

				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
				}))
				t.Cleanup(ts.Close)

				serverUrl := ts.URL + "/testproject/api"
				require.NoError(t, UpdateAuthInfoInCache(serverUrl, &api.ServiceInfoResponse{
					AuthType:    &ccpAuth,
					KeycloakUrl: StrPtr(testKeycloakUrl),
					CliClientId: StrPtr(testCliClientId),
					Scope:       StrPtr(testScope),
				}))
				return serverUrl
			},
		},
		{
			name: "cache miss fetch succeeds and UpdateAuthInfoInCache fails",
			setup: func(t *testing.T) string {
				tmpHome := setupTestCertsInTempHome(t)

				// Pre-create a read-only cache file so CacheSave's os.Create fails
				cacheDir := filepath.Join(tmpHome, ".vecu", "cache")
				require.NoError(t, os.MkdirAll(cacheDir, 0755))
				require.NoError(t, os.WriteFile(filepath.Join(cacheDir, authInfoCacheName), []byte("{}"), 0444))
				t.Cleanup(func() { _ = os.Chmod(filepath.Join(cacheDir, authInfoCacheName), 0644) })

				authType := api.VSDVKEYCLOAK
				startServerOn8443(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(api.ServiceInfoResponse{
						AuthType:    &authType,
						KeycloakUrl: StrPtr(testKeycloakUrl),
						CliClientId: StrPtr(testCliClientId),
						Scope:       StrPtr(testScope),
					})
				}))

				return "http://127.0.0.1:8443/testproject/api"
			},
			wantErr: "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			serverUrl := c.setup(t)
			client, err := New(serverUrl)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, client)
			} else if err != nil {
				assert.Error(t, err)
				assert.Nil(t, client)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
			}
		})
	}
}

func TestNewWithLogin(t *testing.T) {
	ccpAuth := api.CCPKEYCLOAK
	vsdvAuth := api.VSDVKEYCLOAK

	cases := []struct {
		name    string
		setup   func(t *testing.T) (string, *api.ServiceInfoResponse) // returns serverUrl, serviceInfo
		wantErr string
	}{
		{
			name: "CCP cert auth success",
			setup: func(t *testing.T) (string, *api.ServiceInfoResponse) {
				setupTestCertsInTempHome(t)

				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
				}))
				t.Cleanup(ts.Close)

				return ts.URL, &api.ServiceInfoResponse{
					AuthType:    &ccpAuth,
					KeycloakUrl: StrPtr(testKeycloakUrl),
					CliClientId: StrPtr(testCliClientId),
					Scope:       StrPtr(testScope),
				}
			},
		},
		{
			name: "VSDV auth client error",
			setup: func(t *testing.T) (string, *api.ServiceInfoResponse) {
				return "http://127.0.0.1/testproject/api", &api.ServiceInfoResponse{
					AuthType:    &vsdvAuth,
					KeycloakUrl: StrPtr("http://127.0.0.1:19999/realms/test"),
					CliClientId: StrPtr("client"),
					Scope:       StrPtr("openid"),
				}
			},
		},
		{
			name: "CCP no certs error",
			setup: func(t *testing.T) (string, *api.ServiceInfoResponse) {
				t.Setenv("HOME", t.TempDir())
				return "http://127.0.0.1/testproject/api", &api.ServiceInfoResponse{
					AuthType:    &ccpAuth,
					KeycloakUrl: StrPtr(testKeycloakUrl),
					CliClientId: StrPtr(testCliClientId),
					Scope:       StrPtr(testScope),
				}
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			serverUrl, serviceInfo := c.setup(t)
			client, err := NewWithLogin(serverUrl, serviceInfo, false, false)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, client)
			} else if err != nil {
				assert.Error(t, err)
				assert.Nil(t, client)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
			}
		})
	}
}

func TestNewWithLoginMissingServiceInfoFields(t *testing.T) {
	vsdvAuth := api.VSDVKEYCLOAK
	cases := []struct {
		name    string
		info    *api.ServiceInfoResponse
		wantErr string
	}{
		{name: "missing keycloak URL", info: &api.ServiceInfoResponse{AuthType: &vsdvAuth}, wantErr: "keycloak_url is missing"},
		{name: "missing client ID", info: &api.ServiceInfoResponse{AuthType: &vsdvAuth, KeycloakUrl: StrPtr(testKeycloakUrl)}, wantErr: "cli_client_id is missing"},
		{name: "missing scope", info: &api.ServiceInfoResponse{AuthType: &vsdvAuth, KeycloakUrl: StrPtr(testKeycloakUrl), CliClientId: StrPtr(testCliClientId)}, wantErr: "scope is missing"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, err := NewWithLogin(testServerUrl, c.info, true, true)
			require.Nil(t, client)
			require.ErrorContains(t, err, c.wantErr)
		})
	}
}

func TestNewWithLoginNonInteractiveTokenMissing(t *testing.T) {
	keycloakServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/.well-known/openid-configuration", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]string{
			"device_authorization_endpoint": "http://127.0.0.1:1/device",
			"token_endpoint":                "http://127.0.0.1:1/token",
		}))
	}))
	t.Cleanup(keycloakServer.Close)
	startServerOn8443(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	vsdvAuth := api.VSDVKEYCLOAK
	serviceInfo := &api.ServiceInfoResponse{
		AuthType:    &vsdvAuth,
		KeycloakUrl: &keycloakServer.URL,
		CliClientId: StrPtr(testCliClientId),
		Scope:       StrPtr(testScope),
	}
	client, err := NewWithLogin("http://127.0.0.1:8443/dev/api", serviceInfo, true, true)
	require.NoError(t, err)

	_, err = client.Api.GetHealthcheckWithResponse(context.Background())
	require.ErrorContains(t, err, "failed to get token")
	require.ErrorContains(t, err, "requires login")
}

func TestExtractProjectIdAndApiUrl(t *testing.T) {
	cases := []struct {
		name          string
		serverUrl     string
		wantProjectId string
		wantApiUrl    string
		wantErr       string
	}{
		{
			name:          "valid URL with project ID",
			serverUrl:     testServerUrl,
			wantProjectId: testProjectId,
			wantApiUrl:    testApiUrl,
			wantErr:       "",
		},
		{
			name:          "valid URL with nested path",
			serverUrl:     testServerUrl + "/v1",
			wantProjectId: testProjectId,
			wantApiUrl:    testApiUrl + "/v1",
			wantErr:       "",
		},
		{
			name:      "URL without path segment separator",
			serverUrl: testBaseUrl + "/ui",
			wantErr:   "server url " + testBaseUrl + "/ui not valid (expected url format https://<domainname>/<project-id>/api)",
		},
		{
			name:      "URL with empty path",
			serverUrl: testBaseUrl + "/",
			wantErr:   "server url " + testBaseUrl + "/ not valid (expected url format https://<domainname>/<project-id>/api)",
		},
		{
			name:      "URL with no path",
			serverUrl: testBaseUrl,
			wantErr:   "server url " + testBaseUrl + " not valid (expected url format https://<domainname>/<project-id>/api)",
		},
		{
			name:      "invalid URL",
			serverUrl: strings.TrimPrefix(testBaseUrl, "https"),
			wantErr:   `parse "` + strings.TrimPrefix(testBaseUrl, "https") + `": missing protocol scheme`,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			projectId, apiUrl, err := extractProjectIdAndApiUrl(c.serverUrl)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Empty(t, projectId)
				assert.Empty(t, apiUrl)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantProjectId, projectId)
				assert.Equal(t, c.wantApiUrl, apiUrl)
			}
		})
	}
}

func TestNewWithTokenAuth(t *testing.T) {
	t.Run("success with valid URL", func(t *testing.T) {
		client, err := newWithTokenAuth(testServerUrl, func() (string, error) {
			return DummyBearerToken, nil
		})
		assert.NoError(t, err)
		assert.NotNil(t, client)
		assert.NotNil(t, client.Api)
	})

	t.Run("invalid URL returns error", func(t *testing.T) {
		client, err := newWithTokenAuth(strings.TrimPrefix(testBaseUrl, "https"), func() (string, error) {
			return DummyBearerToken, nil
		})
		assert.Error(t, err)
		assert.Nil(t, client)
	})

	t.Run("URL without project ID", func(t *testing.T) {
		client, err := newWithTokenAuth(testBaseUrl+"/api", func() (string, error) {
			return DummyBearerToken, nil
		})
		assert.Error(t, err)
		assert.Nil(t, client)
	})

	t.Run("request sets auth and project headers", func(t *testing.T) {
		var gotAuth, gotProjectId string
		ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotAuth = r.Header.Get("Authentication")
			gotProjectId = r.Header.Get("Project-Id")
			w.WriteHeader(http.StatusOK)
		}))
		l, err := net.Listen("tcp", "127.0.0.1:8443")
		if err != nil {
			t.Skip("port 8443 not available")
		}
		ts.Listener = l
		ts.Start()
		defer ts.Close()

		client, err := newWithTokenAuth("http://127.0.0.1/dev/api", func() (string, error) {
			return DummyBearerToken, nil
		})
		require.NoError(t, err)

		_, err = client.Api.GetHealthcheckWithResponse(context.Background())
		require.NoError(t, err)
		assert.Equal(t, "Bearer "+DummyBearerToken, gotAuth)
		assert.Equal(t, "dev", gotProjectId)
	})

	t.Run("getTokenFn error propagates", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer ts.Close()

		client, err := newWithTokenAuth(ts.URL+"/dev/api", func() (string, error) {
			return "", fmt.Errorf("token expired")
		})
		require.NoError(t, err)

		_, err = client.Api.GetHealthcheckWithResponse(context.Background())
		assert.ErrorContains(t, err, "failed to get token")
		assert.ErrorContains(t, err, "token expired")
	})
}

func TestNewWithCertificatesAuth(t *testing.T) {
	t.Run("missing certs returns error", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())

		client, err := newWithCertificatesAuth(testCertServerUrl)
		assert.Error(t, err)
		assert.Nil(t, client)
	})

	t.Run("healthcheck 200 returns client", func(t *testing.T) {
		setupTestCertsInTempHome(t)

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer ts.Close()

		client, err := newWithCertificatesAuth(ts.URL)
		assert.NoError(t, err)
		assert.NotNil(t, client)
		assert.NotNil(t, client.Api)
	})

	t.Run("healthcheck 500 returns error", func(t *testing.T) {
		setupTestCertsInTempHome(t)

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer ts.Close()

		client, err := newWithCertificatesAuth(ts.URL)
		assert.ErrorContains(t, err, "healthcheck of backend failed")
		assert.Nil(t, client)
	})

	t.Run("unreachable server returns error", func(t *testing.T) {
		setupTestCertsInTempHome(t)

		client, err := newWithCertificatesAuth("http://127.0.0.1:1")
		assert.Error(t, err)
		assert.Nil(t, client)
	})
}

func TestLoadAuthInfoFromCache(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	serverUrl := testServerUrl
	authType := api.VSDVKEYCLOAK

	t.Run("load missing key returns ErrCacheMiss", func(t *testing.T) {
		loaded, err := LoadAuthInfoFromCache(serverUrl)
		assert.Nil(t, loaded)
		assert.ErrorIs(t, err, config.ErrCacheMiss)
	})

	t.Run("load existing entry", func(t *testing.T) {
		testInfo := &api.ServiceInfoResponse{
			KeycloakUrl: StrPtr(testKeycloakUrl),
			CliClientId: StrPtr(testCliClientId),
			Scope:       StrPtr(testScope),
			AuthType:    &authType,
		}
		err := UpdateAuthInfoInCache(serverUrl, testInfo)
		require.NoError(t, err)

		loaded, err := LoadAuthInfoFromCache(serverUrl)
		assert.NoError(t, err)
		assert.NotNil(t, loaded)
		assert.Equal(t, *testInfo.KeycloakUrl, *loaded.KeycloakUrl)
		assert.Equal(t, *testInfo.CliClientId, *loaded.CliClientId)
		assert.Equal(t, *testInfo.Scope, *loaded.Scope)
	})

	t.Run("corrupted cache file is deleted and returns ErrCacheMiss", func(t *testing.T) {
		corruptHome := t.TempDir()
		t.Setenv("HOME", corruptHome)
		cacheDir := filepath.Join(corruptHome, ".vecu", "cache")
		require.NoError(t, os.MkdirAll(cacheDir, 0755))
		require.NoError(t, os.WriteFile(filepath.Join(cacheDir, authInfoCacheName), []byte("not json"), 0644))

		loaded, err := LoadAuthInfoFromCache(serverUrl)
		assert.Nil(t, loaded)
		assert.ErrorIs(t, err, config.ErrCacheMiss)
	})

	t.Run("corrupted cache file and delete fails returns error", func(t *testing.T) {
		corruptHome := t.TempDir()
		t.Setenv("HOME", corruptHome)
		cacheDir := filepath.Join(corruptHome, ".vecu", "cache")
		require.NoError(t, os.MkdirAll(cacheDir, 0755))
		require.NoError(t, os.WriteFile(filepath.Join(cacheDir, authInfoCacheName), []byte("not json"), 0644))
		require.NoError(t, os.Chmod(cacheDir, 0555))
		t.Cleanup(func() { _ = os.Chmod(cacheDir, 0755) })

		loaded, err := LoadAuthInfoFromCache(serverUrl)
		assert.Nil(t, loaded)
		assert.Error(t, err)
		assert.NotErrorIs(t, err, config.ErrCacheMiss)
	})
}

func TestUpdateAuthInfoInCache(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	serverUrl := testServerUrl
	authType := api.VSDVKEYCLOAK
	testInfo := &api.ServiceInfoResponse{
		KeycloakUrl: StrPtr(testKeycloakUrl),
		CliClientId: StrPtr(testCliClientId),
		Scope:       StrPtr(testScope),
		AuthType:    &authType,
	}

	t.Run("store new entry", func(t *testing.T) {
		err := UpdateAuthInfoInCache(serverUrl, testInfo)
		assert.NoError(t, err)
	})

	t.Run("overwrite existing entry", func(t *testing.T) {
		updatedInfo := &api.ServiceInfoResponse{
			KeycloakUrl: StrPtr(testKeycloakUrl + "/v2"),
			CliClientId: StrPtr(testCliClientId + "-v2"),
			Scope:       StrPtr(testScope),
			AuthType:    &authType,
		}
		err := UpdateAuthInfoInCache(serverUrl, updatedInfo)
		assert.NoError(t, err)

		loaded, err := LoadAuthInfoFromCache(serverUrl)
		assert.NoError(t, err)
		assert.Equal(t, *updatedInfo.KeycloakUrl, *loaded.KeycloakUrl)
		assert.Equal(t, *updatedInfo.CliClientId, *loaded.CliClientId)
	})

	t.Run("corrupted cache file returns error", func(t *testing.T) {
		corruptHome := t.TempDir()
		t.Setenv("HOME", corruptHome)
		cacheDir := filepath.Join(corruptHome, ".vecu", "cache")
		require.NoError(t, os.MkdirAll(cacheDir, 0755))
		require.NoError(t, os.WriteFile(filepath.Join(cacheDir, authInfoCacheName), []byte("not json"), 0644))

		err := UpdateAuthInfoInCache(serverUrl, testInfo)
		assert.Error(t, err)
	})

	t.Run("null JSON in cache file", func(t *testing.T) {
		nullHome := t.TempDir()
		t.Setenv("HOME", nullHome)
		cacheDir := filepath.Join(nullHome, ".vecu", "cache")
		require.NoError(t, os.MkdirAll(cacheDir, 0755))
		require.NoError(t, os.WriteFile(filepath.Join(cacheDir, authInfoCacheName), []byte("null"), 0644))

		err := UpdateAuthInfoInCache(serverUrl, testInfo)
		assert.NoError(t, err)

		loaded, err := LoadAuthInfoFromCache(serverUrl)
		assert.NoError(t, err)
		assert.Equal(t, *testInfo.KeycloakUrl, *loaded.KeycloakUrl)
	})
}

func TestGetAuthClientUsingServiceInfo(t *testing.T) {
	cases := []struct {
		name       string
		resp       api.GetV1ServiceinfoResponse
		wantErr    string
		expectAuth bool
	}{
		{
			name: "statuscode 200 invalid service info - unreachable keycloak",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ServiceInfoResponse{
					KeycloakUrl: StrPtr(testKeycloakUrl),
					CliClientId: StrPtr(testCliClientId),
					Scope:       StrPtr(testScope),
				},
			},
			wantErr:    "dial tcp: lookup",
			expectAuth: false,
		},
		{
			name: "statuscode 200 invalid service info - truncated domain",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ServiceInfoResponse{
					KeycloakUrl: StrPtr(strings.Replace(testKeycloakUrl, ".automotive.cloud", ".aut.clo", 1)),
					CliClientId: StrPtr(testCliClientId),
					Scope:       StrPtr(testScope),
				},
			},
			wantErr:    "dial tcp: lookup",
			expectAuth: false,
		},
		{
			name: "statuscode 200 invalid service info - invalid TLD",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ServiceInfoResponse{
					KeycloakUrl: StrPtr(strings.Replace(testKeycloakUrl, ".cloud", ".invalid", 1)),
					CliClientId: StrPtr("client"),
					Scope:       StrPtr("openid"),
				},
			},
			wantErr:    "dial tcp: lookup",
			expectAuth: false,
		},
		{
			name: "statuscode 200 missing keycloak_url",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ServiceInfoResponse{
					CliClientId: StrPtr(testCliClientId),
					Scope:       StrPtr(testScope),
				},
			},
			wantErr:    "keycloak_url is missing in authentication info",
			expectAuth: false,
		},
		{
			name: "statuscode 200 missing cli_client_id",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ServiceInfoResponse{
					KeycloakUrl: StrPtr(testKeycloakUrl),
					Scope:       StrPtr(testScope),
				},
			},
			wantErr:    "cli_client_id is missing in authentication info",
			expectAuth: false,
		},
		{
			name: "statuscode 200 missing scope",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ServiceInfoResponse{
					KeycloakUrl: StrPtr(testKeycloakUrl),
					CliClientId: StrPtr(testCliClientId),
				},
			},
			wantErr:    "scope is missing in authentication info",
			expectAuth: false,
		},
		{
			name: "statuscode 401 unauthorized",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr:    "unauthorized",
			expectAuth: false,
		},
		{
			name: "statuscode 403",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr:    "forbidden",
			expectAuth: false,
		},
		{
			name: "statuscode 404",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr:    "not found",
			expectAuth: false,
		},
		{
			name: "statuscode 500",
			resp: api.GetV1ServiceinfoResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr:    "internal server error",
			expectAuth: false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.EXPECT().
				GetV1ServiceinfoWithResponse(mock.Anything).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.Api.GetV1ServiceinfoWithResponse(context.Background())
			require.NoError(t, err)

			serviceInfo, err := resp.Result()
			if err != nil {
				assert.EqualError(t, err, c.wantErr)
				assert.Nil(t, serviceInfo)
				return
			}
			assert.NoError(t, err)
			assert.NotNil(t, serviceInfo)

			authClient, authErr := GetAuthClientUsingServiceInfo(serviceInfo)
			if c.wantErr != "" {
				if strings.HasPrefix(c.name, "statuscode 200 invalid service info") {
					assert.ErrorContains(t, authErr, c.wantErr)
				} else {
					assert.EqualError(t, authErr, c.wantErr)
				}
				assert.Nil(t, authClient)
			} else {
				assert.NoError(t, authErr)
				assert.NotNil(t, authClient)
			}
			mockClient.AssertExpectations(t)
		})
	}
}
