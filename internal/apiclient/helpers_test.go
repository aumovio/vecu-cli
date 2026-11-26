/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	testVecuName      = "test-vecu"
	testVecuId        = "vecu-test-vecu-abcd"
	testVmName        = "testvm"
	testVmId          = "i-1234567890abcdef0"
	testConfigName    = "test-config"
	testPartitionName = "test-partition"
)

const (
	testCertServerUrl = "https://dev.eks-gateway.example.cloud/dev/api"
)

const (
	testBaseUrl   = "https://dev.vecu.example.cloud"
	testServerUrl = testBaseUrl + "/dev/api"
	testApiUrl    = testBaseUrl + ":8443/dev/api"
	testProjectId = "dev"
)

const (
	testKeycloakUrl = "https://keycloak-dev.vecu.example.cloud/realms/vsdv"
	testCliClientId = "vecu-cli-client"
	testScope       = "openid email offline_access groups"
)

func StrPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func IntPtr(i int) *int {
	return &i
}

func BoolPtr(b bool) *bool {
	return &b
}

func GetHttpResponse(statusCode int) *http.Response {
	rec := httptest.NewRecorder()
	rec.WriteHeader(statusCode)
	return rec.Result()
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func setupTestCertsInTempHome(t *testing.T) string {
	t.Helper()
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	ccpDir := filepath.Join(tmpHome, ".ccp")
	require.NoError(t, os.MkdirAll(ccpDir, 0755))
	createTestCerts(t, ccpDir)
	return tmpHome
}
