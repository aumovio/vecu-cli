/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package authclient

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractClaims(t *testing.T) {
	cases := []struct {
		name    string
		token   string
		wantErr string
		wantSub string
	}{
		{
			name:    "valid JWT",
			token:   makeTestJWT(time.Now().Add(1 * time.Hour)),
			wantSub: "test-user",
		},
		{
			name:    "invalid token",
			token:   "not-a-jwt",
			wantErr: "failed to parse token",
		},
		{
			name:    "empty token",
			token:   "",
			wantErr: "failed to parse token",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			claims, err := ExtractClaims(c.token)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, claims)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, claims)
				assert.Equal(t, c.wantSub, (*claims)["sub"])
			}
		})
	}
}

func TestIsTokenValidForSeconds(t *testing.T) {
	cases := []struct {
		name      string
		token     string
		threshold int
		wantExp   bool
		wantErr   string
	}{
		{
			name:      "token valid for longer than threshold",
			token:     makeTestJWT(time.Now().Add(1 * time.Hour)),
			threshold: 120,
			wantExp:   false,
		},
		{
			name:      "token expiring within threshold",
			token:     makeTestJWT(time.Now().Add(30 * time.Second)),
			threshold: 120,
			wantExp:   true,
		},
		{
			name:      "already expired token",
			token:     makeTestJWT(time.Now().Add(-1 * time.Hour)),
			threshold: 0,
			wantExp:   true,
		},
		{
			name:      "invalid token returns error",
			token:     "garbage",
			threshold: 0,
			wantErr:   "failed to parse token",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expired, err := IsTokenValidForSeconds(c.token, c.threshold)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantExp, expired)
			}
		})
	}
}
