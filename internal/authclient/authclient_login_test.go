/*
Copyright 2025 AUMOVIO. All rights reserved.
*/

package authclient

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogin(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T) *AuthClient
		wantErr string
		wantAT  string
	}{
		{
			name: "login success stores token in cache",
			setup: func(t *testing.T) *AuthClient {
				setupTempHome(t)
				callCount := 0
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					callCount++
					if callCount == 1 {
						// device auth request
						require.NoError(t, json.NewEncoder(w).Encode(AuthResponse{
							DeviceCode:              "dev-code",
							UserCode:                "USER",
							VerificationUri:         "http://example.com/device",
							VerificationUriComplete: "http://example.com/device?code=USER",
							ExpiresIn:               600,
							Interval:                0,
						}))
						return
					}
					// token request
					require.NoError(t, json.NewEncoder(w).Encode(Token{
						AccessToken:  "login-at",
						RefreshToken: "login-rt",
					}))
				}))
				t.Cleanup(ts.Close)
				return &AuthClient{
					deviceAuthEndpoint: ts.URL,
					tokenEndpoint:      ts.URL,
					vsdvClientId:       testCliClientId,
					vsdvScope:          testScope,
				}
			},
			wantAT: "login-at",
		},
		{
			name: "login device auth request fails",
			setup: func(t *testing.T) *AuthClient {
				setupTempHome(t)
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusInternalServerError)
				}))
				t.Cleanup(ts.Close)
				return &AuthClient{
					deviceAuthEndpoint: ts.URL,
					tokenEndpoint:      ts.URL,
					vsdvClientId:       testCliClientId,
					vsdvScope:          testScope,
				}
			},
			wantErr: "500",
		},
		{
			name: "login token request returns error",
			setup: func(t *testing.T) *AuthClient {
				setupTempHome(t)
				callCount := 0
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					callCount++
					if callCount == 1 {
						require.NoError(t, json.NewEncoder(w).Encode(AuthResponse{
							DeviceCode:              "dev-code",
							UserCode:                "USER",
							VerificationUri:         "http://example.com/device",
							VerificationUriComplete: "http://example.com/device?code=USER",
							ExpiresIn:               600,
							Interval:                0,
						}))
						return
					}
					w.WriteHeader(http.StatusBadRequest)
					require.NoError(t, json.NewEncoder(w).Encode(Token{Error: "expired_token"}))
				}))
				t.Cleanup(ts.Close)
				return &AuthClient{
					deviceAuthEndpoint: ts.URL,
					tokenEndpoint:      ts.URL,
					vsdvClientId:       testCliClientId,
					vsdvScope:          testScope,
				}
			},
			wantErr: "expired_token",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ac := c.setup(t)
			token, err := ac.Login(testKeycloakUrl, true)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, token)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, token)
				assert.Equal(t, c.wantAT, token.AccessToken)

				// Verify token was cached
				loaded, err := ac.loadTokenFromCache(testKeycloakUrl)
				require.NoError(t, err)
				assert.Equal(t, c.wantAT, loaded.AccessToken)
			}
		})
	}
}

func TestRequestToken(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		wantErr string
		wantAT  string
	}{
		{
			name: "success on first poll",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				require.NoError(t, json.NewEncoder(w).Encode(Token{
					AccessToken:  "polled-at",
					RefreshToken: "polled-rt",
				}))
			}),
			wantAT: "polled-at",
		},
		{
			name: "success with error field on 200",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				require.NoError(t, json.NewEncoder(w).Encode(Token{
					Error: "unexpected_error",
				}))
			}),
			wantErr: "error from Keycloak: unexpected_error",
		},
		{
			name: "authorization_pending then success",
			handler: func() http.HandlerFunc {
				callCount := 0
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					callCount++
					w.Header().Set("Content-Type", "application/json")
					if callCount == 1 {
						w.WriteHeader(http.StatusBadRequest)
						require.NoError(t, json.NewEncoder(w).Encode(Token{Error: "authorization_pending"}))
						return
					}
					w.WriteHeader(http.StatusOK)
					require.NoError(t, json.NewEncoder(w).Encode(Token{
						AccessToken:  "after-pending-at",
						RefreshToken: "after-pending-rt",
					}))
				})
			}(),
			wantAT: "after-pending-at",
		},
		{
			name: "slow_down then success",
			handler: func() http.HandlerFunc {
				callCount := 0
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					callCount++
					w.Header().Set("Content-Type", "application/json")
					if callCount == 1 {
						w.WriteHeader(http.StatusBadRequest)
						require.NoError(t, json.NewEncoder(w).Encode(Token{Error: "slow_down"}))
						return
					}
					w.WriteHeader(http.StatusOK)
					require.NoError(t, json.NewEncoder(w).Encode(Token{
						AccessToken:  "after-slowdown-at",
						RefreshToken: "after-slowdown-rt",
					}))
				})
			}(),
			wantAT: "after-slowdown-at",
		},
		{
			name: "bad request with unknown error",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				require.NoError(t, json.NewEncoder(w).Encode(Token{Error: "invalid_grant"}))
			}),
			wantErr: "error from Keycloak: invalid_grant",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ts := httptest.NewServer(c.handler)
			defer ts.Close()

			ac := &AuthClient{
				tokenEndpoint: ts.URL,
				vsdvClientId:  testCliClientId,
			}

			token, err := ac.requestToken("device-code-123", 0)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, token)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, token)
				assert.Equal(t, c.wantAT, token.AccessToken)
			}
		})
	}

	t.Run("unreachable server", func(t *testing.T) {
		ac := &AuthClient{
			tokenEndpoint: "http://127.0.0.1:19999/token",
			vsdvClientId:  testCliClientId,
		}
		token, err := ac.requestToken("device-code", 0)
		assert.Error(t, err)
		assert.Nil(t, token)
	})
}

func TestLoginCacheUpdateFails(t *testing.T) {
	setupTempHome(t)
	callCount := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		callCount++
		if callCount == 1 {
			require.NoError(t, json.NewEncoder(w).Encode(AuthResponse{
				DeviceCode:              "dev-code",
				UserCode:                "USER",
				VerificationUri:         "http://example.com/device",
				VerificationUriComplete: "http://example.com/device?code=USER",
				ExpiresIn:               600,
				Interval:                0,
			}))
			return
		}
		require.NoError(t, json.NewEncoder(w).Encode(Token{AccessToken: "at", RefreshToken: "rt"}))
	}))
	t.Cleanup(ts.Close)

	// Corrupt the cache to make updateTokenInCache fail
	writeCorruptedTokenCache(t)

	ac := &AuthClient{
		deviceAuthEndpoint: ts.URL,
		tokenEndpoint:      ts.URL,
		vsdvClientId:       testCliClientId,
		vsdvScope:          testScope,
	}

	token, err := ac.Login(testKeycloakUrl, true)
	assert.Error(t, err)
	assert.Nil(t, token)
}
