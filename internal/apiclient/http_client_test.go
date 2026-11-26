/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetCert_WithValidCerts(t *testing.T) {
	setupTestCertsInTempHome(t)

	cert, err := getCert()
	assert.NoError(t, err)
	assert.NotEmpty(t, cert.Certificate)
}

func TestGetCert_MissingFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	_, err := getCert()
	assert.Error(t, err)
}

func TestGetAuthenticatedHttpClient_WithValidCerts(t *testing.T) {
	setupTestCertsInTempHome(t)

	client, err := GetAuthenticatedHttpClient()
	assert.NoError(t, err)
	assert.NotNil(t, client)
	assert.NotNil(t, client.Transport)
	assert.NotNil(t, client.Jar)
}

func TestGetAuthenticatedHttpClient_MissingCerts(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	client, err := GetAuthenticatedHttpClient()
	assert.Error(t, err)
	assert.Nil(t, client)
}

// Helper functions

// createTestCerts generates a self-signed cert+key pair in the given directory.
func createTestCerts(t *testing.T, dir string) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(time.Hour),
	}

	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	require.NoError(t, err)

	certFile, err := os.Create(filepath.Join(dir, "client.bundle.pem"))
	require.NoError(t, err)
	require.NoError(t, pem.Encode(certFile, &pem.Block{Type: "CERTIFICATE", Bytes: certDER}))
	certFile.Close()

	keyBytes, err := x509.MarshalECPrivateKey(key)
	require.NoError(t, err)

	keyFile, err := os.Create(filepath.Join(dir, "client.key.pem"))
	require.NoError(t, err)
	require.NoError(t, pem.Encode(keyFile, &pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes}))
	keyFile.Close()
}
