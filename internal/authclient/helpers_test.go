/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package authclient

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"

	"github.com/aumovio/vecu-cli/internal/filesystem"
)

const (
	testKeycloakBase  = "https://keycloak-dev.vecu.example.cloud"
	testKeycloakUrl   = testKeycloakBase + "/realms/vsdv"
	testKeycloakQaUrl = "https://keycloak-qa.vecu.example.cloud/realms/vsdv"
	testCliClientId   = "vecu-cli-client"
	testScope         = "openid email offline_access groups"
)

const (
	testAccessToken1  = "at1"
	testAccessToken2  = "at2"
	testRefreshToken1 = "rt1"
	testRefreshToken2 = "rt2"
)

// makeTestJWT creates an unsigned JWT with the given expiry for testing.
func makeTestJWT(exp time.Time) string {
	token := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"exp": exp.Unix(),
		"sub": "test-user",
	})
	s, _ := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	return s
}

func setupTempHome(t *testing.T) string {
	t.Helper()
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	return tmpHome
}

func writeCorruptedTokenCache(t *testing.T) {
	t.Helper()
	setupTempHome(t)
	require.NoError(t, filesystem.EnsureDirs())
	require.NoError(t, os.WriteFile(filepath.Join(filesystem.CacheDir(), "backend_token"), []byte("not json"), 0644))
}
