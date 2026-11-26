/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package authclient

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewOIDCProvider(t *testing.T) {
	cases := []struct {
		name        string
		keycloakUrl string
		wantUrl     string
	}{
		{
			name:        "standard URL",
			keycloakUrl: testKeycloakBase + "/realms/test",
			wantUrl:     testKeycloakBase + "/realms/test/.well-known/openid-configuration",
		},
		{
			name:        "URL with trailing slash",
			keycloakUrl: testKeycloakBase + "/realms/test/",
			wantUrl:     testKeycloakBase + "/realms/test/.well-known/openid-configuration",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			provider := NewOIDCProvider(c.keycloakUrl)
			assert.Equal(t, c.wantUrl, provider.config.url)
		})
	}
}

func TestOIDCProvider_Discover(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		wantErr string
	}{
		{
			name: "valid discovery response",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				require.NoError(t, json.NewEncoder(w).Encode(OIDCDiscoveryResponse{
					DeviceAuthEndpoint: testKeycloakBase + "/auth/device",
					TokenEndpoint:      testKeycloakBase + "/auth/token",
				}))
			}),
		},
		{
			name: "invalid JSON response",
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

			provider := OIDCProvider{config: ProviderConfig{url: ts.URL}}
			resp, err := provider.Discover()
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, resp)
				assert.Equal(t, testKeycloakBase+"/auth/device", resp.DeviceAuthEndpoint)
				assert.Equal(t, testKeycloakBase+"/auth/token", resp.TokenEndpoint)
			}
		})
	}

	t.Run("unreachable server", func(t *testing.T) {
		provider := OIDCProvider{config: ProviderConfig{url: "http://127.0.0.1:19999"}}
		resp, err := provider.Discover()
		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}
