/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package authclient

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/aumovio/vecu-cli/internal/filesystem"
)

func TestAuthResponse_String(t *testing.T) {
	resp := &AuthResponse{
		DeviceCode:              "dc123",
		UserCode:                "ABCD-EFGH",
		VerificationUri:         testKeycloakBase + "/device",
		VerificationUriComplete: testKeycloakBase + "/device?user_code=ABCD-EFGH",
		ExpiresIn:               600,
		Interval:                5,
	}
	s := resp.String()
	assert.Contains(t, s, "dc123")
	assert.Contains(t, s, "ABCD-EFGH")
	assert.Contains(t, s, testKeycloakBase+"/device")
	assert.Contains(t, s, "600 seconds")
	assert.Contains(t, s, "5 seconds")
}

func TestAccessTokenExpired(t *testing.T) {
	cases := []struct {
		name    string
		token   Token
		wantExp bool
		wantErr string
	}{
		{
			name:    "valid access token",
			token:   Token{AccessToken: makeTestJWT(time.Now().Add(1 * time.Hour))},
			wantExp: false,
		},
		{
			name:    "expired access token",
			token:   Token{AccessToken: makeTestJWT(time.Now().Add(30 * time.Second))},
			wantExp: true,
		},
		{
			name:    "malformed access token",
			token:   Token{AccessToken: "bad"},
			wantErr: "failed to parse token",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expired, err := c.token.accessTokenExpired()
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantExp, expired)
			}
		})
	}
}

func TestRefreshTokenExpired(t *testing.T) {
	cases := []struct {
		name    string
		token   Token
		wantExp bool
		wantErr string
	}{
		{
			name:    "valid refresh token",
			token:   Token{RefreshToken: makeTestJWT(time.Now().Add(1 * time.Hour))},
			wantExp: false,
		},
		{
			name:    "expired refresh token",
			token:   Token{RefreshToken: makeTestJWT(time.Now().Add(-1 * time.Minute))},
			wantExp: true,
		},
		{
			name:    "malformed refresh token",
			token:   Token{RefreshToken: "bad"},
			wantErr: "failed to parse token",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expired, err := c.token.refreshTokenExpired()
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantExp, expired)
			}
		})
	}
}

func TestNew(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T) string // returns keycloakUrl
		wantErr string
	}{
		{
			name: "success with mock OIDC discovery",
			setup: func(t *testing.T) string {
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					require.NoError(t, json.NewEncoder(w).Encode(OIDCDiscoveryResponse{
						DeviceAuthEndpoint: testKeycloakBase + "/device",
						TokenEndpoint:      testKeycloakBase + "/token",
					}))
				}))
				t.Cleanup(ts.Close)
				return ts.URL
			},
		},
		{
			name: "discovery fails with unreachable server",
			setup: func(t *testing.T) string {
				return "http://127.0.0.1:19999"
			},
			wantErr: "connection refused",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			keycloakUrl := c.setup(t)
			ac, err := New(ServiceAuthInfo{
				KeycloakUrl: keycloakUrl,
				CliClientId: testCliClientId,
				Scope:       testScope,
			})
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, ac)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, ac)
				assert.Equal(t, testCliClientId, ac.vsdvClientId)
				assert.Equal(t, testScope, ac.vsdvScope)
			}
		})
	}
}

func TestUpdateTokenInCache(t *testing.T) {
	ac := &AuthClient{}

	cases := []struct {
		name    string
		setup   func(t *testing.T)
		token   Token
		wantErr string
	}{
		{
			name: "store new token on cache miss",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			token: Token{AccessToken: testAccessToken1, RefreshToken: testRefreshToken1},
		},
		{
			name: "overwrite existing token",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{AccessToken: "old"}))
			},
			token: Token{AccessToken: "new", RefreshToken: "rt"},
		},
		{
			name: "preserves tokens for other keycloak URLs",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{AccessToken: "other"}))
			},
			token: Token{AccessToken: testAccessToken1},
		},
		{
			name: "corrupted cache file returns error",
			setup: func(t *testing.T) {
				writeCorruptedTokenCache(t)
			},
			token:   Token{AccessToken: testAccessToken1},
			wantErr: "invalid character",
		},
		{
			name: "CacheSave fails on read-only cache dir",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				require.NoError(t, os.Chmod(filesystem.CacheDir(), 0555))
				t.Cleanup(func() { _ = os.Chmod(filesystem.CacheDir(), 0755) })
			},
			token:   Token{AccessToken: testAccessToken1},
			wantErr: "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			err := ac.updateTokenInCache(testKeycloakUrl, c.token)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				// Verify the token was saved correctly
				loaded, err := ac.loadTokenFromCache(testKeycloakUrl)
				require.NoError(t, err)
				assert.Equal(t, c.token.AccessToken, loaded.AccessToken)
			}
		})
	}

	t.Run("preserves other URL tokens after update", func(t *testing.T) {
		setupTempHome(t)
		require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{AccessToken: testAccessToken1}))
		require.NoError(t, ac.updateTokenInCache(testKeycloakQaUrl, Token{AccessToken: testAccessToken2}))

		loaded, err := ac.loadTokenFromCache(testKeycloakUrl)
		require.NoError(t, err)
		assert.Equal(t, testAccessToken1, loaded.AccessToken)

		loaded, err = ac.loadTokenFromCache(testKeycloakQaUrl)
		require.NoError(t, err)
		assert.Equal(t, testAccessToken2, loaded.AccessToken)
	})
}

func TestLoadTokenFromCache(t *testing.T) {
	ac := &AuthClient{}

	cases := []struct {
		name        string
		setup       func(t *testing.T)
		keycloakUrl string
		wantErr     string
		wantToken   *Token
	}{
		{
			name: "load existing token",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{AccessToken: testAccessToken1, RefreshToken: testRefreshToken1}))
			},
			keycloakUrl: testKeycloakUrl,
			wantToken:   &Token{AccessToken: testAccessToken1, RefreshToken: testRefreshToken1},
		},
		{
			name: "missing key returns ErrCacheMiss",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{AccessToken: testAccessToken1}))
			},
			keycloakUrl: testKeycloakQaUrl,
			wantErr:     config.ErrCacheMiss.Error(),
		},
		{
			name: "no cache file returns ErrCacheMiss",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			keycloakUrl: testKeycloakUrl,
			wantErr:     config.ErrCacheMiss.Error(),
		},
		{
			name: "corrupted cache is deleted and returns ErrCacheMiss",
			setup: func(t *testing.T) {
				writeCorruptedTokenCache(t)
			},
			keycloakUrl: testKeycloakUrl,
			wantErr:     config.ErrCacheMiss.Error(),
		},
		{
			name: "corrupted cache and delete fails returns error",
			setup: func(t *testing.T) {
				writeCorruptedTokenCache(t)
				require.NoError(t, os.Chmod(filesystem.CacheDir(), 0555))
				t.Cleanup(func() { _ = os.Chmod(filesystem.CacheDir(), 0755) })
			},
			keycloakUrl: testKeycloakUrl,
			wantErr:     "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			token, err := ac.loadTokenFromCache(c.keycloakUrl)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, token)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, token)
				assert.Equal(t, c.wantToken.AccessToken, token.AccessToken)
				assert.Equal(t, c.wantToken.RefreshToken, token.RefreshToken)
			}
		})
	}
}

func TestRefreshToken(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T) *AuthClient
		wantErr string
		wantAT  string
	}{
		{
			name: "success refreshes and caches",
			setup: func(t *testing.T) *AuthClient {
				setupTempHome(t)
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					require.NoError(t, json.NewEncoder(w).Encode(Token{AccessToken: "refreshed-at", RefreshToken: "refreshed-rt"}))
				}))
				t.Cleanup(ts.Close)
				return &AuthClient{tokenEndpoint: ts.URL, vsdvClientId: testCliClientId}
			},
			wantAT: "refreshed-at",
		},
		{
			name: "refresh request fails",
			setup: func(t *testing.T) *AuthClient {
				setupTempHome(t)
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusUnauthorized)
				}))
				t.Cleanup(ts.Close)
				return &AuthClient{tokenEndpoint: ts.URL, vsdvClientId: testCliClientId}
			},
			wantErr: "refreshing token failed",
		},
		{
			name: "cache update fails after refresh",
			setup: func(t *testing.T) *AuthClient {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					// Make cache dir read-only after first response so CacheSave fails
					_ = os.Chmod(filesystem.CacheDir(), 0555)
					w.Header().Set("Content-Type", "application/json")
					require.NoError(t, json.NewEncoder(w).Encode(Token{AccessToken: "at", RefreshToken: "rt"}))
				}))
				t.Cleanup(func() {
					_ = os.Chmod(filesystem.CacheDir(), 0755)
					ts.Close()
				})
				return &AuthClient{tokenEndpoint: ts.URL, vsdvClientId: testCliClientId}
			},
			wantErr: "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ac := c.setup(t)
			token, err := ac.RefreshToken(testKeycloakUrl, "old-rt")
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

func TestLoadAndVerifyToken(t *testing.T) {
	validAccessToken := makeTestJWT(time.Now().Add(1 * time.Hour))
	validRefreshToken := makeTestJWT(time.Now().Add(24 * time.Hour))
	expiredAccessToken := makeTestJWT(time.Now().Add(30 * time.Second))
	expiredRefreshToken := makeTestJWT(time.Now().Add(-1 * time.Minute))

	cases := []struct {
		name        string
		setup       func(t *testing.T)
		keycloakUrl string
		wantErr     error
		wantAnyErr  bool
		wantToken   bool
	}{
		{
			name: "valid tokens",
			setup: func(t *testing.T) {
				setupTempHome(t)
				ac := &AuthClient{}
				require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{
					AccessToken:  validAccessToken,
					RefreshToken: validRefreshToken,
				}))
			},
			keycloakUrl: testKeycloakUrl,
			wantToken:   true,
		},
		{
			name: "no cached token returns ErrVecuLoginRequired",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			keycloakUrl: testKeycloakUrl,
			wantErr:     ErrVecuLoginRequired,
		},
		{
			name: "expired refresh token returns ErrRefreshTokenExpired",
			setup: func(t *testing.T) {
				setupTempHome(t)
				ac := &AuthClient{}
				require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{
					AccessToken:  validAccessToken,
					RefreshToken: expiredRefreshToken,
				}))
			},
			keycloakUrl: testKeycloakUrl,
			wantErr:     ErrRefreshTokenExpired,
			wantToken:   true,
		},
		{
			name: "expired access token returns ErrAccessTokenExpired",
			setup: func(t *testing.T) {
				setupTempHome(t)
				ac := &AuthClient{}
				require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{
					AccessToken:  expiredAccessToken,
					RefreshToken: validRefreshToken,
				}))
			},
			keycloakUrl: testKeycloakUrl,
			wantErr:     ErrAccessTokenExpired,
			wantToken:   true,
		},
		{
			name: "malformed refresh token returns ErrRefreshTokenExpired",
			setup: func(t *testing.T) {
				setupTempHome(t)
				ac := &AuthClient{}
				require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{
					AccessToken:  validAccessToken,
					RefreshToken: "bad",
				}))
			},
			keycloakUrl: testKeycloakUrl,
			wantErr:     ErrRefreshTokenExpired,
			wantToken:   true,
		},
		{
			name: "malformed access token returns ErrAccessTokenExpired",
			setup: func(t *testing.T) {
				setupTempHome(t)
				ac := &AuthClient{}
				require.NoError(t, ac.updateTokenInCache(testKeycloakUrl, Token{
					AccessToken:  "bad",
					RefreshToken: validRefreshToken,
				}))
			},
			keycloakUrl: testKeycloakUrl,
			wantErr:     ErrAccessTokenExpired,
			wantToken:   true,
		},
		{
			name: "cache load error (non-ErrCacheMiss) returns error",
			setup: func(t *testing.T) {
				writeCorruptedTokenCache(t)
				// Make cache dir read-only so CacheDelete also fails
				require.NoError(t, os.Chmod(filesystem.CacheDir(), 0555))
				t.Cleanup(func() {
					_ = os.Chmod(filesystem.CacheDir(), 0755)
				})
			},
			keycloakUrl: testKeycloakUrl,
			wantAnyErr:  true,
			wantToken:   false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			ac := &AuthClient{}
			token, err := ac.LoadAndVerifyToken(c.keycloakUrl)
			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
			} else if c.wantAnyErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			if c.wantToken {
				assert.NotNil(t, token)
			} else {
				assert.Nil(t, token)
			}
		})
	}
}

func TestRequestDeviceAuth(t *testing.T) {
	cases := []struct {
		name       string
		handler    http.HandlerFunc
		wantErr    string
		wantDevice string
	}{
		{
			name: "success",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "POST", r.Method)
				assert.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
				w.Header().Set("Content-Type", "application/json")
				require.NoError(t, json.NewEncoder(w).Encode(AuthResponse{
					DeviceCode:              "device123",
					UserCode:                "USER-CODE",
					VerificationUri:         testKeycloakBase + "/device",
					VerificationUriComplete: testKeycloakBase + "/device?code=USER-CODE",
					ExpiresIn:               600,
					Interval:                5,
				}))
			}),
			wantDevice: "device123",
		},
		{
			name: "server returns 500",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			}),
			wantErr: "500",
		},
		{
			name: "server returns invalid JSON",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, "not json")
			}),
			wantErr: "invalid character",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ts := httptest.NewServer(c.handler)
			defer ts.Close()

			ac := &AuthClient{
				deviceAuthEndpoint: ts.URL,
				vsdvClientId:       testCliClientId,
				vsdvScope:          testScope,
			}

			resp, err := ac.requestDeviceAuth()
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, resp)
				assert.Equal(t, c.wantDevice, resp.DeviceCode)
			}
		})
	}

	t.Run("unreachable server", func(t *testing.T) {
		ac := &AuthClient{
			deviceAuthEndpoint: "http://127.0.0.1:19999/auth",
			vsdvClientId:       testCliClientId,
			vsdvScope:          testScope,
		}
		resp, err := ac.requestDeviceAuth()
		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestRequestRefreshToken(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		wantErr string
		wantAT  string
	}{
		{
			name: "success",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "POST", r.Method)
				assert.Equal(t, "refresh_token", r.FormValue("grant_type"))
				assert.Equal(t, testRefreshToken2, r.FormValue("refresh_token"))
				w.Header().Set("Content-Type", "application/json")
				require.NoError(t, json.NewEncoder(w).Encode(Token{
					AccessToken:  "new-at",
					RefreshToken: "new-rt",
				}))
			}),
			wantAT: "new-at",
		},
		{
			name: "server returns 401",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
			}),
			wantErr: "token refresh failed with status",
		},
		{
			name: "server returns invalid JSON on 200",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, "not json")
			}),
			wantErr: "invalid character",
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

			token, err := ac.requestRefreshToken(testRefreshToken2)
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
		token, err := ac.requestRefreshToken(testRefreshToken2)
		assert.Error(t, err)
		assert.Nil(t, token)
	})
}
