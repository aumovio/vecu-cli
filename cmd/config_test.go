/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigCommandMetadata(t *testing.T) {
	require.Equal(t, "config", configCmd.Use)
	require.Equal(t, "Manage project configuration", configCmd.Short)
	require.Equal(t, "Config command is used to set a new project URL, vizualize the current project and all configured projects.", configCmd.Long)
}

func TestConfigCommandIsAddedToRoot(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), configCmd)
}

func TestConfigViewCommandMetadata(t *testing.T) {
	require.Equal(t, "view", configViewCmd.Use)
	require.Equal(t, "View the current configuration", configViewCmd.Short)
	require.Equal(t, "Displays the current configuration of the vecu-cli.", configViewCmd.Long)
}

func TestConfigViewCommandIsWiredToConfig(t *testing.T) {
	require.Contains(t, configCmd.Commands(), configViewCmd)
}

func TestConfigCurrentProjectCommandMetadata(t *testing.T) {
	require.Equal(t, "current-project", configCurrentProjectCmd.Use)
	require.Equal(t, "Show the current project", configCurrentProjectCmd.Short)
	require.Equal(t, "Shows the current project that is set in the configuration file.", configCurrentProjectCmd.Long)
}

func TestConfigCurrentProjectCommandIsWiredToConfig(t *testing.T) {
	require.Contains(t, configCmd.Commands(), configCurrentProjectCmd)
}

func TestConfigSetProjectCommandMetadata(t *testing.T) {
	require.Equal(t, "set-project <apiURL>", configSetProjectCmd.Use)
	require.Equal(t, "Set a vECU project", configSetProjectCmd.Short)
	require.Contains(t, configSetProjectCmd.Long, "Adds a new vECU project to the configuration file")
	require.Contains(t, configSetProjectCmd.Long, "Quickstart guide on the UI")
}

func TestConfigSetProjectCommandIsWiredToConfig(t *testing.T) {
	require.Contains(t, configCmd.Commands(), configSetProjectCmd)
}

func TestConfigSetProjectFlags(t *testing.T) {
	noBrowserFlag := configSetProjectCmd.Flags().Lookup("no-browser")
	require.NotNil(t, noBrowserFlag)
	require.Equal(t, "false", noBrowserFlag.DefValue)
	require.Equal(t, "do not open browser for login", noBrowserFlag.Usage)

	nonInteractiveFlag := configSetProjectCmd.Flags().Lookup("non-interactive")
	require.NotNil(t, nonInteractiveFlag)
	require.Equal(t, "false", nonInteractiveFlag.DefValue)
	require.Equal(t, "run command in non-interactive mode", nonInteractiveFlag.Usage)
}

func TestConfigSetProjectValidArgsFunctionWithAlreadyProvidedArg(t *testing.T) {
	completions, directive := configSetProjectCmd.ValidArgsFunction(configSetProjectCmd, []string{"already-present"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestConfigSetProjectNonInteractiveFlagBoundToViperCI(t *testing.T) {
	original := viper.GetBool("ci")
	t.Cleanup(func() {
		_ = configSetProjectCmd.Flags().Set("non-interactive", "false")
		viper.Set("ci", original)
	})

	err := configSetProjectCmd.Flags().Set("non-interactive", "true")
	require.NoError(t, err)
	require.True(t, viper.GetBool("ci"))
}

func TestConfigCurrentProjectRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := configCurrentProjectCmd.RunE(configCurrentProjectCmd, []string{})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestConfigViewRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := configViewCmd.RunE(configViewCmd, []string{})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestConfigViewRunESuccess(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg := &config.Config{
		Projects: []config.VecuProject{
			config.NewVecuProject("http://127.0.0.1/project-a/api"),
			config.NewVecuProject("http://127.0.0.1/project-b/api"),
		},
		CurrentProject: config.NewVecuProject("http://127.0.0.1/project-b/api"),
	}
	require.NoError(t, config.SaveConfig(cfg))

	expectedJSON, err := json.MarshalIndent(cfg, "", "  ")
	require.NoError(t, err)

	output := captureStdout(t, func() {
		err := configViewCmd.RunE(configViewCmd, []string{})
		require.NoError(t, err)
	})
	require.Equal(t, string(expectedJSON)+"\n", output)
}

func TestConfigSetProjectRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "you must specify a project id and a tenant id"},
		{name: "two arguments", args: []string{"url1", "url2"}, wantErr: "you must specify a project id and a tenant id"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := configSetProjectCmd.RunE(configSetProjectCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestIsServerUrlValidReturnsClientError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	authType := api.CCPKEYCLOAK

	err := isServerUrlValid("https://server/project/api", &api.ServiceInfoResponse{AuthType: &authType}, true, true)

	require.Error(t, err)
}

func TestConfigSetProjectRunEReturnsServiceInfoError(t *testing.T) {
	err := configSetProjectCmd.RunE(configSetProjectCmd, []string{"not-a-valid-server-url"})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "server url not-a-valid-server-url not valid")
}

func TestIsServerUrlValidHealthcheckBranches(t *testing.T) {
	cases := []struct {
		name       string
		secondCall func(http.ResponseWriter)
		wantErr    string
	}{
		{name: "success", secondCall: func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusOK)
		}},
		{name: "unhealthy", secondCall: func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}, wantErr: "healthcheck of server"},
		{name: "request error", secondCall: func(w http.ResponseWriter) {
			hijacker := w.(http.Hijacker)
			connection, _, err := hijacker.Hijack()
			require.NoError(t, err)
			require.NoError(t, connection.Close())
		}, wantErr: "EOF"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupConfigSetProjectClientCertificate(t)
			requestCount := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requestCount++
				if requestCount == 1 {
					w.WriteHeader(http.StatusOK)
					return
				}
				c.secondCall(w)
			}))
			t.Cleanup(server.Close)

			authType := api.CCPKEYCLOAK
			err := isServerUrlValid(server.URL, &api.ServiceInfoResponse{AuthType: &authType}, true, true)
			if c.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				assert.Contains(t, err.Error(), c.wantErr)
			}
		})
	}
}

func setupConfigSetProjectClientCertificate(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	certificateDir := filepath.Join(home, ".ccp")
	require.NoError(t, os.MkdirAll(certificateDir, 0o700))

	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	certificateTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "config-setproject-test"},
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
	}
	certificateDER, err := x509.CreateCertificate(rand.Reader, certificateTemplate, certificateTemplate, &privateKey.PublicKey, privateKey)
	require.NoError(t, err)

	certificateFile, err := os.Create(filepath.Join(certificateDir, "client.bundle.pem"))
	require.NoError(t, err)
	require.NoError(t, pem.Encode(certificateFile, &pem.Block{Type: "CERTIFICATE", Bytes: certificateDER}))
	require.NoError(t, certificateFile.Close())

	privateKeyBytes, err := x509.MarshalECPrivateKey(privateKey)
	require.NoError(t, err)
	keyFile, err := os.Create(filepath.Join(certificateDir, "client.key.pem"))
	require.NoError(t, err)
	require.NoError(t, pem.Encode(keyFile, &pem.Block{Type: "EC PRIVATE KEY", Bytes: privateKeyBytes}))
	require.NoError(t, keyFile.Close())
}
