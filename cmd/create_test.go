/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestCreateCommandMetadata(t *testing.T) {
	require.Equal(t, "create <vecuName> --config <vecuConfigName> --version <vecuConfigVersion> --partitions <part1,part2>", createCmd.Use)
	require.Equal(t, "Create a vECU", createCmd.Short)
	require.Contains(t, createCmd.Long, "Creates a new vECU")
	require.Contains(t, createCmd.Example, "vecu create <user>-vecu")
}

func TestCreateCommandIsWiredToRoot(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), createCmd)
}

func TestCreateCommandFlags(t *testing.T) {
	noWaitFlag := createCmd.Flags().Lookup("no-wait")
	require.NotNil(t, noWaitFlag)
	require.Equal(t, "false", noWaitFlag.DefValue)

	configFlag := createCmd.Flags().Lookup("config")
	require.NotNil(t, configFlag)

	versionFlag := createCmd.Flags().Lookup("version")
	require.NotNil(t, versionFlag)

	partitionsFlag := createCmd.Flags().Lookup("partitions")
	require.NotNil(t, partitionsFlag)
	require.Equal(t, "p", partitionsFlag.Shorthand)

	fromFileFlag := createCmd.Flags().Lookup("from-file")
	require.NotNil(t, fromFileFlag)
}

func TestCreateCommandRunEArgumentValidation(t *testing.T) {
	err := createCmd.RunE(createCmd, []string{})
	require.EqualError(t, err, "expected exactly one argument, got 0")

	err = createCmd.RunE(createCmd, []string{"one", "two"})
	require.EqualError(t, err, "expected exactly one argument, got 2")
}

func TestCreateCommandRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return errors.New("usage failed") })
	err := createCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestCreateCommandFlagCompletionsNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	configCompletion, ok := createCmd.GetFlagCompletionFunc("config")
	require.True(t, ok)
	completions, directive := configCompletion(createCmd, []string{"vecu-1"}, "cfg")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	versionCompletion, ok := createCmd.GetFlagCompletionFunc("version")
	require.True(t, ok)
	completions, directive = versionCompletion(createCmd, []string{"vecu-1"}, "v")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	partitionsCompletion, ok := createCmd.GetFlagCompletionFunc("partitions")
	require.True(t, ok)
	completions, directive = partitionsCompletion(createCmd, []string{"vecu-1"}, "li")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestCreateCommandRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := createCmd.RunE(createCmd, []string{"vecu-1"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestCreateCommandRunEApiClientCreationError(t *testing.T) {
	origNoWait := createNoWait
	origConfigName := vecuConfigName
	origConfigVersion := vecuConfigVersion
	origPartitions := vecuPartitions
	origConfigPath := vecuConfigPath
	t.Cleanup(func() {
		createNoWait = origNoWait
		vecuConfigName = origConfigName
		vecuConfigVersion = origConfigVersion
		vecuPartitions = origPartitions
		vecuConfigPath = origConfigPath
	})

	createNoWait = true
	vecuConfigName = "cfg"
	vecuConfigVersion = ""
	vecuPartitions = nil
	vecuConfigPath = ""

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

	err := createCmd.RunE(createCmd, []string{"vecu-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestCreateCommandRunENoWaitReleasedConfigSuccess(t *testing.T) {
	origNoWait := createNoWait
	origConfigName := vecuConfigName
	origConfigVersion := vecuConfigVersion
	origPartitions := vecuPartitions
	origConfigPath := vecuConfigPath
	t.Cleanup(func() {
		createNoWait = origNoWait
		vecuConfigName = origConfigName
		vecuConfigVersion = origConfigVersion
		vecuPartitions = origPartitions
		vecuConfigPath = origConfigPath
	})

	createNoWait = true
	vecuConfigName = "cfg"
	vecuConfigVersion = "1.2.3"
	vecuPartitions = []string{" linux ", "qnx"}
	vecuConfigPath = ""

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)

		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, "vecu-1", requestBody["displayName"])

		configuration, ok := requestBody["configuration"].(map[string]any)
		require.True(t, ok)
		require.Equal(t, "released", configuration["configType"])
		require.Equal(t, "cfg", configuration["configName"])
		require.Equal(t, "1.2.3", configuration["version"])
		require.Equal(t, []any{"linux", "qnx"}, configuration["partitionsToStart"])

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"displayName": "vecu-1"}))
	})
	startVecuAPI8443Server(t, mux)

	err := createCmd.RunE(createCmd, []string{"vecu-1"})
	require.NoError(t, err)
}

func TestCreateCommandRunECreateVecuError(t *testing.T) {
	origNoWait := createNoWait
	origConfigName := vecuConfigName
	origConfigVersion := vecuConfigVersion
	origPartitions := vecuPartitions
	origConfigPath := vecuConfigPath
	t.Cleanup(func() {
		createNoWait = origNoWait
		vecuConfigName = origConfigName
		vecuConfigVersion = origConfigVersion
		vecuPartitions = origPartitions
		vecuConfigPath = origConfigPath
	})

	createNoWait = true
	vecuConfigName = "cfg"
	vecuConfigVersion = ""
	vecuPartitions = nil
	vecuConfigPath = ""

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "create failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := createCmd.RunE(createCmd, []string{"vecu-1"})
	require.EqualError(t, err, "create failed")
}

func TestCreateCommandRunEWaitPollError(t *testing.T) {
	origNoWait := createNoWait
	origConfigName := vecuConfigName
	origConfigVersion := vecuConfigVersion
	origPartitions := vecuPartitions
	origConfigPath := vecuConfigPath
	t.Cleanup(func() {
		createNoWait = origNoWait
		vecuConfigName = origConfigName
		vecuConfigVersion = origConfigVersion
		vecuPartitions = origPartitions
		vecuConfigPath = origConfigPath
	})

	createNoWait = false
	vecuConfigName = "cfg"
	vecuConfigVersion = ""
	vecuPartitions = nil
	vecuConfigPath = ""

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"displayName": "vecu-1"}))
	})
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "poll failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := createCmd.RunE(createCmd, []string{"vecu-1"})
	require.EqualError(t, err, "poll failed")
}

func TestCreateCommandRunEWaitSuccess(t *testing.T) {
	origNoWait := createNoWait
	origConfigName := vecuConfigName
	origConfigVersion := vecuConfigVersion
	origPartitions := vecuPartitions
	origConfigPath := vecuConfigPath
	t.Cleanup(func() {
		createNoWait = origNoWait
		vecuConfigName = origConfigName
		vecuConfigVersion = origConfigVersion
		vecuPartitions = origPartitions
		vecuConfigPath = origConfigPath
	})

	createNoWait = false
	vecuConfigName = "cfg"
	vecuConfigVersion = ""
	vecuPartitions = nil
	vecuConfigPath = ""

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"displayName": "vecu-1"}))
	})
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"displayName": "vecu-1",
			"vecuId":      "id-1",
			"state":       map[string]any{"ui": "Active"},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := createCmd.RunE(createCmd, []string{"vecu-1"})
	require.NoError(t, err)
}

func TestCreateCommandRunENoWaitCustomConfigSuccess(t *testing.T) {
	origNoWait := createNoWait
	origConfigName := vecuConfigName
	origConfigVersion := vecuConfigVersion
	origPartitions := vecuPartitions
	origConfigPath := vecuConfigPath
	t.Cleanup(func() {
		createNoWait = origNoWait
		vecuConfigName = origConfigName
		vecuConfigVersion = origConfigVersion
		vecuPartitions = origPartitions
		vecuConfigPath = origConfigPath
	})

	createNoWait = true
	vecuConfigName = ""
	vecuConfigVersion = ""
	vecuPartitions = nil
	vecuConfigPath = filepath.Join(t.TempDir(), "custom.yaml")
	require.NoError(t, os.WriteFile(vecuConfigPath, []byte("configType: custom\nfoo: bar\n"), 0o644))

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)

		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, "vecu-1", requestBody["displayName"])

		configuration, ok := requestBody["configuration"].(map[string]any)
		require.True(t, ok)
		require.Equal(t, "custom", configuration["configType"])
		require.Equal(t, "bar", configuration["foo"])

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"displayName": "vecu-1"}))
	})
	startVecuAPI8443Server(t, mux)

	err := createCmd.RunE(createCmd, []string{"vecu-1"})
	require.NoError(t, err)
}

func TestCreateCommandRunECustomConfigLoadError(t *testing.T) {
	origNoWait := createNoWait
	origConfigName := vecuConfigName
	origConfigVersion := vecuConfigVersion
	origPartitions := vecuPartitions
	origConfigPath := vecuConfigPath
	t.Cleanup(func() {
		createNoWait = origNoWait
		vecuConfigName = origConfigName
		vecuConfigVersion = origConfigVersion
		vecuPartitions = origPartitions
		vecuConfigPath = origConfigPath
	})

	createNoWait = true
	vecuConfigName = ""
	vecuConfigVersion = ""
	vecuPartitions = nil
	vecuConfigPath = "/path/does/not/exist.yaml"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	err := createCmd.RunE(createCmd, []string{"vecu-1"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to load custom configuration")
}

func TestConvertToPartitionNamesTrimsWhitespace(t *testing.T) {
	result := convertToPartitionNames([]string{" linux ", "qnx", "  android  "})
	require.NotNil(t, result)
	require.Len(t, *result, 3)
	require.Equal(t, "linux", string((*result)[0]))
	require.Equal(t, "qnx", string((*result)[1]))
	require.Equal(t, "android", string((*result)[2]))
}

func TestLoadCustomConfigFromFileSuccess(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "custom.yaml")
	yamlContent := "configType: custom\nfoo: bar\ncount: 3\n"
	require.NoError(t, os.WriteFile(configPath, []byte(yamlContent), 0o644))

	customConfig, err := loadCustomConfigFromFile(configPath)
	require.NoError(t, err)
	require.NotNil(t, customConfig)
	require.Equal(t, "custom", string(customConfig.ConfigType))

	fooValue, ok := customConfig.Get("foo")
	require.True(t, ok)
	require.Equal(t, "bar", fooValue)
}

func TestLoadCustomConfigFromFileReadError(t *testing.T) {
	_, err := loadCustomConfigFromFile("/path/does/not/exist.yaml")
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to read config file")
}

func TestLoadCustomConfigFromFileUnmarshalError(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "bad.yaml")
	yamlContent := "configType: ["
	require.NoError(t, os.WriteFile(configPath, []byte(yamlContent), 0o644))

	_, err := loadCustomConfigFromFile(configPath)
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to parse YAML config")
}

func TestLoadCustomConfigFromFileMarshalError(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "bad-marshal.yaml")
	yamlContent := "configType: custom\nfoo: .nan\n"
	require.NoError(t, os.WriteFile(configPath, []byte(yamlContent), 0o644))

	_, err := loadCustomConfigFromFile(configPath)
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to convert YAML to JSON")
}

func TestLoadCustomConfigFromFileTypedUnmarshalError(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "bad-type.yaml")
	yamlContent := "configType: 123\n"
	require.NoError(t, os.WriteFile(configPath, []byte(yamlContent), 0o644))

	_, err := loadCustomConfigFromFile(configPath)
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to unmarshal into VECUCustomConfiguration")
}
