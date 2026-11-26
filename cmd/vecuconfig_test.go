/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVecuconfigCommandsMetadata(t *testing.T) {
	require.Equal(t, "vecuconfig", vecuconfigCmd.Use)
	require.NotEmpty(t, vecuconfigCmd.Short)

	require.Equal(t, "create <configName> <configFile>", vecuconfigCreateCmd.Use)
	require.Equal(t, "delete <config>", vecuconfigDeleteCmd.Use)
	require.Equal(t, "get <config>", vecuconfigGetCmd.Use)
	require.Equal(t, "get-quota <vecuConfigName>", vecuconfigGetQuotaCmd.Use)
	require.Equal(t, "list (<vecuConfigName>)", vecuconfigListCmd.Use)
	require.Equal(t, "set-quota <vecuConfigName> <quotaValue>", vecuconfiSetQuotaCmd.Use)
}

func TestVecuconfigCommandsWiring(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), vecuconfigCmd)
	require.Contains(t, vecuconfigCmd.Commands(), vecuconfigCreateCmd)
	require.Contains(t, vecuconfigCmd.Commands(), vecuconfigDeleteCmd)
	require.Contains(t, vecuconfigCmd.Commands(), vecuconfigGetCmd)
	require.Contains(t, vecuconfigCmd.Commands(), vecuconfigGetQuotaCmd)
	require.Contains(t, vecuconfigCmd.Commands(), vecuconfigListCmd)
	require.Contains(t, vecuconfigCmd.Commands(), vecuconfiSetQuotaCmd)
}

func TestVecuconfigCommandFlags(t *testing.T) {
	deleteVersionFlag := vecuconfigDeleteCmd.Flags().Lookup("version")
	require.NotNil(t, deleteVersionFlag)

	getVersionFlag := vecuconfigGetCmd.Flags().Lookup("version")
	require.NotNil(t, getVersionFlag)

	listOutputFlag := vecuconfigListCmd.Flags().Lookup("output")
	require.NotNil(t, listOutputFlag)
	require.Equal(t, "o", listOutputFlag.Shorthand)
	require.Equal(t, "table", listOutputFlag.DefValue)

	listAllFlag := vecuconfigListCmd.Flags().Lookup("all")
	require.NotNil(t, listAllFlag)
	require.Equal(t, "a", listAllFlag.Shorthand)
	require.Equal(t, "false", listAllFlag.DefValue)
}

func TestVecuconfigParamsDefaults(t *testing.T) {
	require.Equal(t, "", vecuConfigName)
	require.Equal(t, "", vecuConfigVersion)
	require.Nil(t, vecuPartitions)
	require.Equal(t, "", vecuConfigPath)
}

func TestFormatPartitions(t *testing.T) {
	require.Equal(t, "none", formatPartitions(nil))
	parts := []api.PartitionName{"linux", "android"}
	require.Equal(t, "linux, android", formatPartitions(&parts))
}

func TestGetLatestVecuConfigAsList(t *testing.T) {
	name := api.ConfigName("cfg")
	inst := api.InstanceType("large")
	now := time.Now().UTC()
	list := api.ListVECUConfigResponse{{
		ConfigName: &name,
		Versions: &[]api.ConfigurationVersion{
			{Version: "1.0.0", InstanceType: &inst, ReleaseDate: &now},
			{Version: "1.2.0", InstanceType: &inst, ReleaseDate: &now},
		},
	}}

	latest, err := GetLatestVecuConfigAsList(list, &name)
	require.NoError(t, err)
	require.Len(t, *latest, 1)
	require.Len(t, *(*latest)[0].Versions, 1)
	require.Equal(t, "1.2.0", (*(*latest)[0].Versions)[0].Version)

	emptyVersions := api.ListVECUConfigResponse{{ConfigName: &name, Versions: &[]api.ConfigurationVersion{}}}
	_, err = GetLatestVecuConfigAsList(emptyVersions, &name)
	require.Error(t, err)

	notFound := api.ConfigName("other")
	_, err = GetLatestVecuConfigAsList(list, &notFound)
	require.Error(t, err)
}

func TestPrintVecuConfigurationList(t *testing.T) {
	require.NoError(t, printVecuConfigurationList(api.ListVECUConfigResponse{}, "table", nil))
	require.NoError(t, printVecuConfigurationList(api.ListVECUConfigResponse{}, "json", nil))
	require.Error(t, printVecuConfigurationList(api.ListVECUConfigResponse{}, "yaml", nil))
}

func TestBuildQuotaMap(t *testing.T) {
	require.Empty(t, buildQuotaMap(nil))

	resp := &api.ListGetQuotasResponse{
		QuotasForEachVecuConfig: []struct {
			ConfigName         api.ConfigName `json:"configName"`
			Quota              api.QuotaValue `json:"quota"`
			RemainingAllowance int            `json:"remainingAllowance"`
		}{
			{ConfigName: "cfg1", Quota: 5, RemainingAllowance: 3},
			{ConfigName: "cfg2", Quota: -1, RemainingAllowance: -1},
		},
	}
	m := buildQuotaMap(resp)
	require.Equal(t, quotaInfo{quota: 5, remaining: 3}, m["cfg1"])
	require.Equal(t, quotaInfo{quota: -1, remaining: -1}, m["cfg2"])
}

func TestLookupQuota(t *testing.T) {
	m := map[api.ConfigName]quotaInfo{
		"cfg1": {quota: 5, remaining: 3},
	}
	q, r := lookupQuota(m, "cfg1")
	require.Equal(t, "5", q)
	require.Equal(t, "3", r)

	q, r = lookupQuota(m, "missing")
	require.Equal(t, "N/A", q)
	require.Equal(t, "N/A", r)
}

func TestVecuconfigCreateRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "expected exactly two argument, got 0"},
		{name: "one argument", args: []string{"cfg"}, wantErr: "expected exactly two argument, got 1"},
		{name: "three arguments", args: []string{"cfg", "file", "extra"}, wantErr: "expected exactly two argument, got 3"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestVecuconfigCreateRunEFileNotFound(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, []string{"my-config", "/nonexistent/path/file.yaml"})
	require.Error(t, err)
}

func TestVecuconfigCreateRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	// Create a temp file to pass file stat check
	tmpFile := t.TempDir() + "/config.yaml"
	require.NoError(t, os.WriteFile(tmpFile, []byte("configType: custom"), 0644))

	err := vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, []string{"my-config", tmpFile})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVecuconfigCreateRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return errors.New("usage failed") })
	err := vecuconfigCreateCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVecuconfigCreateRunEOpenError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	tempDir := t.TempDir()
	requestPath := filepath.Join(tempDir, "config.yaml")
	require.NoError(t, os.WriteFile(requestPath, []byte("configType: custom"), 0o000))

	err := vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, []string{"my-config", requestPath})
	require.Error(t, err)
}

func TestVecuconfigCreateRunEApiClientCreationError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	tempDir := t.TempDir()
	requestPath := filepath.Join(tempDir, "config.yaml")
	require.NoError(t, os.WriteFile(requestPath, []byte("configType: custom"), 0o644))

	serverURL := "http://127.0.0.1/project/api"
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject(serverURL)}))

	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache(serverURL, &api.ServiceInfoResponse{
		AuthType:    &authType,
		CliClientId: &clientID,
		KeycloakUrl: &emptyKeycloak,
		Scope:       &scope,
	}))

	err := vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, []string{"my-config", requestPath})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVecuconfigCreateRunEUploadError(t *testing.T) {
	tempDir := t.TempDir()
	requestPath := filepath.Join(tempDir, "config.yaml")
	require.NoError(t, os.WriteFile(requestPath, []byte("configType: custom"), 0o644))

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "my-config", r.URL.Query().Get("configName"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "upload failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, []string{"my-config", requestPath})
	require.EqualError(t, err, "upload failed")
}

func TestVecuconfigCreateRunESuccessFromFile(t *testing.T) {
	tempDir := t.TempDir()
	requestPath := filepath.Join(tempDir, "config.yaml")
	require.NoError(t, os.WriteFile(requestPath, []byte("configType: custom"), 0o644))

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "my-config", r.URL.Query().Get("configName"))
		require.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data")
		require.NoError(t, r.ParseMultipartForm(1024*1024))
		file, header, err := r.FormFile("file")
		require.NoError(t, err)
		require.NoError(t, file.Close())
		require.Equal(t, "config.yaml", header.Filename)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "uploaded"}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, []string{"my-config", requestPath})
		require.NoError(t, err)
	})
	require.Contains(t, output, "✅ CREATE vECU configuration successful")
	require.Contains(t, output, "Created vECU Configuration")
}

func TestVecuconfigCreateRunESuccessFromStdin(t *testing.T) {
	tempDir := t.TempDir()
	stdinFile := filepath.Join(tempDir, "stdin.yaml")
	require.NoError(t, os.WriteFile(stdinFile, []byte("configType: custom"), 0o644))
	f, err := os.Open(stdinFile)
	require.NoError(t, err)
	defer f.Close()

	originalStdin := os.Stdin
	os.Stdin = f
	t.Cleanup(func() { os.Stdin = originalStdin })

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "my-config", r.URL.Query().Get("configName"))
		require.NoError(t, r.ParseMultipartForm(1024*1024))
		file, header, err := r.FormFile("file")
		require.NoError(t, err)
		require.NoError(t, file.Close())
		require.Equal(t, "config.yaml", header.Filename)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "uploaded"}))
	})
	startVecuAPI8443Server(t, mux)

	err = vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, []string{"my-config", "-"})
	require.NoError(t, err)
}

type failingCloseMultipartWriter struct{}

func (f *failingCloseMultipartWriter) CreateFormFile(fieldname, filename string) (io.Writer, error) {
	return &bytes.Buffer{}, nil
}

func (f *failingCloseMultipartWriter) Close() error {
	return errors.New("writer close failed")
}

func (f *failingCloseMultipartWriter) FormDataContentType() string {
	return "multipart/form-data"
}

func TestVecuconfigCreateRunECopyErrorFromStdin(t *testing.T) {
	tempDir := t.TempDir()
	stdinFile := filepath.Join(tempDir, "stdin.yaml")
	require.NoError(t, os.WriteFile(stdinFile, []byte("configType: custom"), 0o644))
	f, err := os.Open(stdinFile)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	originalStdin := os.Stdin
	os.Stdin = f
	t.Cleanup(func() { os.Stdin = originalStdin })

	err = vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, []string{"my-config", "-"})
	require.Error(t, err)
}

func TestVecuconfigCreateRunEWriterCloseError(t *testing.T) {
	originalWriterFactory := vecuconfigCreateNewMultipartWriter
	t.Cleanup(func() { vecuconfigCreateNewMultipartWriter = originalWriterFactory })
	vecuconfigCreateNewMultipartWriter = func(body *bytes.Buffer) vecuconfigCreateMultipartWriter {
		return &failingCloseMultipartWriter{}
	}

	tempDir := t.TempDir()
	stdinFile := filepath.Join(tempDir, "stdin.yaml")
	require.NoError(t, os.WriteFile(stdinFile, []byte("configType: custom"), 0o644))
	f, err := os.Open(stdinFile)
	require.NoError(t, err)
	defer f.Close()

	originalStdin := os.Stdin
	os.Stdin = f
	t.Cleanup(func() { os.Stdin = originalStdin })

	err = vecuconfigCreateCmd.RunE(vecuconfigCreateCmd, []string{"my-config", "-"})
	require.EqualError(t, err, "writer close failed")
}

func TestVecuconfigGetQuotaRunEArgumentValidation(t *testing.T) {
	err := vecuconfigGetQuotaCmd.RunE(vecuconfigGetQuotaCmd, []string{"arg1", "arg2"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected maximum one argument, got 2")
}

func TestVecuconfigGetQuotaRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	cases := []struct {
		name string
		args []string
	}{
		{name: "no args (all quotas)", args: []string{}},
		{name: "with config name", args: []string{"my-config"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := vecuconfigGetQuotaCmd.RunE(vecuconfigGetQuotaCmd, c.args)
			require.EqualError(t, err, config.ErrNotConfigured.Error())
		})
	}
}

func TestVecuconfigSetQuotaRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "expected exactly two arguments, got 0"},
		{name: "one argument", args: []string{"cfg"}, wantErr: "expected exactly two arguments, got 1"},
		{name: "three arguments", args: []string{"cfg", "1", "extra"}, wantErr: "expected exactly two arguments, got 3"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := vecuconfiSetQuotaCmd.RunE(vecuconfiSetQuotaCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestVecuconfigSetQuotaRunEInvalidQuotaValue(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "non-numeric value", args: []string{"cfg", "abc"}, wantErr: "invalid quota value: abc"},
		{name: "less than -1", args: []string{"cfg", "-5"}, wantErr: "invalid quota value: -5"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := vecuconfiSetQuotaCmd.RunE(vecuconfiSetQuotaCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestVecuconfigSetQuotaValidArgsFunctionWithArgs(t *testing.T) {
	completions, directive := vecuconfiSetQuotaCmd.ValidArgsFunction(vecuconfiSetQuotaCmd, []string{"already-present"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVecuconfigSetQuotaValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := vecuconfiSetQuotaCmd.ValidArgsFunction(vecuconfiSetQuotaCmd, []string{}, "cfg")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVecuconfigSetQuotaRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	cases := []struct {
		name string
		args []string
	}{
		{name: "valid quota -1", args: []string{"cfg", "-1"}},
		{name: "valid quota 0", args: []string{"cfg", "0"}},
		{name: "valid quota 5", args: []string{"cfg", "5"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := vecuconfiSetQuotaCmd.RunE(vecuconfiSetQuotaCmd, c.args)
			require.EqualError(t, err, config.ErrNotConfigured.Error())
		})
	}
}

func TestVecuconfigSetQuotaRunEApiClientCreationError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	serverURL := "http://127.0.0.1/project/api"
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject(serverURL)}))

	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache(serverURL, &api.ServiceInfoResponse{
		AuthType:    &authType,
		CliClientId: &clientID,
		KeycloakUrl: &emptyKeycloak,
		Scope:       &scope,
	}))

	err := vecuconfiSetQuotaCmd.RunE(vecuconfiSetQuotaCmd, []string{"cfg", "1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVecuconfigSetQuotaRunESetQuotaError(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/quota/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, float64(1), requestBody["quotaForThisVecuConfig"])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "set quota failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vecuconfiSetQuotaCmd.RunE(vecuconfiSetQuotaCmd, []string{"cfg", "1"})
	require.EqualError(t, err, "set quota failed")
}

func TestVecuconfigSetQuotaRunESuccessMessages(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	cases := []struct {
		name            string
		args            []string
		expectedBody    float64
		responseQuota   int
		expectedMessage string
	}{
		{
			name:            "unlimited",
			args:            []string{"cfg", "-1"},
			expectedBody:    -1,
			responseQuota:   -1,
			expectedMessage: "Quota for vECU configuration 'cfg' updated successfully: unlimited instances allowed\n",
		},
		{
			name:            "single instance",
			args:            []string{"cfg", "1"},
			expectedBody:    1,
			responseQuota:   1,
			expectedMessage: "Quota for vECU configuration 'cfg' updated successfully: 1 instance allowed\n",
		},
		{
			name:            "multiple instances",
			args:            []string{"cfg", "5"},
			expectedBody:    5,
			responseQuota:   5,
			expectedMessage: "Quota for vECU configuration 'cfg' updated successfully: 5 instances allowed\n",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/project/api/v1/quota/cfg", func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, http.MethodPut, r.Method)
				var requestBody map[string]any
				require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
				require.Equal(t, c.expectedBody, requestBody["quotaForThisVecuConfig"])
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"quotaForThisVecuConfig": c.responseQuota}))
			})
			startVecuAPI8443Server(t, mux)

			output := captureStdout(t, func() {
				err := vecuconfiSetQuotaCmd.RunE(vecuconfiSetQuotaCmd, c.args)
				require.NoError(t, err)
			})
			require.Equal(t, c.expectedMessage, output)
		})
	}
}

func TestVecuconfigDeleteRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "expected exactly one argument, got 0"},
		{name: "two arguments", args: []string{"cfg1", "cfg2"}, wantErr: "expected exactly one argument, got 2"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := vecuconfigDeleteCmd.RunE(vecuconfigDeleteCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestVecuconfigDeleteRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := vecuconfigDeleteCmd.RunE(vecuconfigDeleteCmd, []string{"my-config"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVecuconfigGetRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "expected exactly one argument, got 0"},
		{name: "two arguments", args: []string{"cfg1", "cfg2"}, wantErr: "expected exactly one argument, got 2"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := vecuconfigGetCmd.RunE(vecuconfigGetCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestVecuconfigGetRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return assert.AnError })
	err := vecuconfigGetCmd.RunE(cmd, []string{})
	require.EqualError(t, err, assert.AnError.Error())
}

func TestVecuconfigGetRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := vecuconfigGetCmd.RunE(vecuconfigGetCmd, []string{"my-config"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVecuconfigGetVersionFlagCompletionBranches(t *testing.T) {
	completion, ok := vecuconfigGetCmd.GetFlagCompletionFunc("version")
	require.True(t, ok)

	completions, directive := completion(vecuconfigGetCmd, []string{}, "v")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	t.Setenv("HOME", t.TempDir())
	completions, directive = completion(vecuconfigGetCmd, []string{"cfg"}, "v")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVecuconfigGetRunEApiClientCreationError(t *testing.T) {
	origVersion := vecuConfigVersion
	t.Cleanup(func() { vecuConfigVersion = origVersion })
	vecuConfigVersion = ""

	t.Setenv("HOME", t.TempDir())
	serverURL := "http://127.0.0.1/project/api"
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject(serverURL)}))

	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache(serverURL, &api.ServiceInfoResponse{
		AuthType:    &authType,
		CliClientId: &clientID,
		KeycloakUrl: &emptyKeycloak,
		Scope:       &scope,
	}))

	err := vecuconfigGetCmd.RunE(vecuconfigGetCmd, []string{"cfg"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVecuconfigGetRunEGetConfigError(t *testing.T) {
	origVersion := vecuConfigVersion
	t.Cleanup(func() { vecuConfigVersion = origVersion })
	vecuConfigVersion = ""

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Empty(t, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "get config failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vecuconfigGetCmd.RunE(vecuconfigGetCmd, []string{"cfg"})
	require.EqualError(t, err, "get config failed")
}

func TestVecuconfigGetRunESuccess(t *testing.T) {
	origVersion := vecuConfigVersion
	t.Cleanup(func() { vecuConfigVersion = origVersion })
	vecuConfigVersion = "1.0.0"

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "1.0.0", r.URL.Query().Get("version"))
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("config: value\n"))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vecuconfigGetCmd.RunE(vecuconfigGetCmd, []string{"cfg"})
		require.NoError(t, err)
	})
	require.Equal(t, "config: value\n", output)
}

func TestVecuconfigValidArgsFunctionWithArgs(t *testing.T) {
	cases := []struct {
		name string
		cmd  *cobra.Command
	}{
		{name: "create has no ValidArgsFunction"},
		{name: "delete", cmd: vecuconfigDeleteCmd},
		{name: "get", cmd: vecuconfigGetCmd},
		{name: "get-quota", cmd: vecuconfigGetQuotaCmd},
		{name: "list", cmd: vecuconfigListCmd},
	}

	for _, c := range cases {
		if c.cmd == nil {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			completions, directive := c.cmd.ValidArgsFunction(c.cmd, []string{"already-present"}, "")
			require.Nil(t, completions)
			require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
		})
	}
}

func TestVecuconfigListRunEArgumentValidation(t *testing.T) {
	err := vecuconfigListCmd.RunE(vecuconfigListCmd, []string{"arg1", "arg2"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected maximum one argument, got 2")
}

func TestVecuconfigListRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	cases := []struct {
		name string
		args []string
	}{
		{name: "no args (all configs)", args: []string{}},
		{name: "with config name", args: []string{"my-config"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := vecuconfigListCmd.RunE(vecuconfigListCmd, c.args)
			require.EqualError(t, err, config.ErrNotConfigured.Error())
		})
	}
}
