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
	"strings"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestVmconfigCommandsMetadata(t *testing.T) {
	require.Equal(t, "vmconfig", vmConfigCmd.Use)
	require.NotEmpty(t, vmConfigCmd.Short)

	require.Equal(t, "get <vmConfigName>", vmconfigGetCmd.Use)
	require.Equal(t, "list <vmConfigName>", vmconfigListCmd.Use)
	require.Equal(t, "resources", vmconfigResourcesCmd.Use)
	require.Equal(t, "create <configName>", vmConfigCreateCmd.Use)
	require.Equal(t, "update <configName>", vmConfigUpdateCmd.Use)
	require.Equal(t, "delete <vmConfigName> [--version <version>]", vmconfigDeleteCmd.Use)
}

func TestVmconfigCommandsWiring(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), vmConfigCmd)
	require.Contains(t, vmConfigCmd.Commands(), vmconfigGetCmd)
	require.Contains(t, vmConfigCmd.Commands(), vmconfigListCmd)
	require.Contains(t, vmConfigCmd.Commands(), vmconfigResourcesCmd)
	require.Contains(t, vmConfigCmd.Commands(), vmConfigCreateCmd)
	require.Contains(t, vmConfigCmd.Commands(), vmConfigUpdateCmd)
	require.Contains(t, vmConfigCmd.Commands(), vmconfigDeleteCmd)
}

func TestVmconfigCommandFlags(t *testing.T) {
	deleteVersionFlag := vmconfigDeleteCmd.Flags().Lookup("version")
	require.NotNil(t, deleteVersionFlag)
	require.Equal(t, "", deleteVersionFlag.DefValue)

	getVersionFlag := vmconfigGetCmd.Flags().Lookup("version")
	require.NotNil(t, getVersionFlag)
	require.Equal(t, "", getVersionFlag.DefValue)

	listOutputFlag := vmconfigListCmd.Flags().Lookup("output")
	require.NotNil(t, listOutputFlag)
	require.Equal(t, "o", listOutputFlag.Shorthand)
	require.Equal(t, "table", listOutputFlag.DefValue)

	listAllFlag := vmconfigListCmd.Flags().Lookup("all")
	require.NotNil(t, listAllFlag)
	require.Equal(t, "a", listAllFlag.Shorthand)
	require.Equal(t, "false", listAllFlag.DefValue)

	resourcesOutputFlag := vmconfigResourcesCmd.Flags().Lookup("output")
	require.NotNil(t, resourcesOutputFlag)
	require.Equal(t, "o", resourcesOutputFlag.Shorthand)
	require.Equal(t, "table", resourcesOutputFlag.DefValue)

	updateVersionFlag := vmConfigUpdateCmd.Flags().Lookup("version")
	require.NotNil(t, updateVersionFlag)

	updateFileFlag := vmConfigUpdateCmd.Flags().Lookup("file")
	require.NotNil(t, updateFileFlag)
}

func TestVmconfigGetCommandRunEArgumentValidation(t *testing.T) {
	err := vmconfigGetCmd.RunE(vmconfigGetCmd, []string{})
	require.EqualError(t, err, "expected exactly one argument, got 0")

	err = vmconfigGetCmd.RunE(vmconfigGetCmd, []string{"one", "two"})
	require.EqualError(t, err, "expected exactly one argument, got 2")
}

func TestVmconfigGetRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return errors.New("usage failed") })
	err := vmconfigGetCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmconfigGetValidArgsFunctionBranches(t *testing.T) {
	completions, directive := vmconfigGetCmd.ValidArgsFunction(vmconfigGetCmd, []string{"already"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	t.Setenv("HOME", t.TempDir())
	completions, directive = vmconfigGetCmd.ValidArgsFunction(vmconfigGetCmd, []string{}, "cfg")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmconfigGetVersionFlagCompletionBranches(t *testing.T) {
	completion, ok := vmconfigGetCmd.GetFlagCompletionFunc("version")
	require.True(t, ok)

	completions, directive := completion(vmconfigGetCmd, []string{}, "v")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	t.Setenv("HOME", t.TempDir())
	completions, directive = completion(vmconfigGetCmd, []string{"cfg"}, "v")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmconfigGetRunEApiClientCreationError(t *testing.T) {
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

	err := vmconfigGetCmd.RunE(vmconfigGetCmd, []string{"cfg"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmconfigGetRunEGetVmConfigError(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	origVersion := vmConfigVersion
	t.Cleanup(func() { vmConfigVersion = origVersion })
	vmConfigVersion = ""

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Empty(t, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "get failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigGetCmd.RunE(vmconfigGetCmd, []string{"cfg"})
	require.EqualError(t, err, "get failed")
}

func TestVmconfigGetRunESuccess(t *testing.T) {
	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	origVersion := vmConfigVersion
	t.Cleanup(func() { vmConfigVersion = origVersion })
	vmConfigVersion = "v1.0.0"

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "v1.0.0", r.URL.Query().Get("version"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"imageId":      "ami-123",
			"instanceType": "t3.large",
			"ebsVolumes":   []map[string]any{},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigGetCmd.RunE(vmconfigGetCmd, []string{"cfg"})
	require.NoError(t, err)
}

func TestVmconfigDeleteCommandRunEArgumentValidation(t *testing.T) {
	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{})
	require.EqualError(t, err, "expected exactly one argument, got 0")

	err = vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"one", "two"})
	require.EqualError(t, err, "expected exactly one argument, got 2")
}

func TestVmconfigDeleteCommandRunEArgumentValidationUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error {
		return errors.New("usage failed")
	})

	err := vmconfigDeleteCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestVmconfigDeleteCommandValidArgsFunction(t *testing.T) {
	completions, directive := vmconfigDeleteCmd.ValidArgsFunction(vmconfigDeleteCmd, []string{"already"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	t.Setenv("HOME", t.TempDir())
	completions, directive = vmconfigDeleteCmd.ValidArgsFunction(vmconfigDeleteCmd, []string{}, "cfg")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmconfigDeleteCommandVersionFlagCompletion(t *testing.T) {
	completion, ok := vmconfigDeleteCmd.GetFlagCompletionFunc("version")
	require.True(t, ok)

	completions, directive := completion(vmconfigDeleteCmd, []string{}, "v")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	t.Setenv("HOME", t.TempDir())
	completions, directive = completion(vmconfigDeleteCmd, []string{"cfg"}, "v")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmconfigDeleteCommandRunEApiClientCreationError(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = ""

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

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmconfigDeleteCommandRunEDeleteAllApiError(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = ""

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "delete failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.EqualError(t, err, "delete failed")
}

func TestVmconfigDeleteCommandRunEDeleteAllAcceptedDefaultMessage(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = ""

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"configName": "cfg",
			"status":     "accepted",
			"versions":   []string{"v1"},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.NoError(t, err)
}

func TestVmconfigDeleteCommandRunEDeleteAllAcceptedCustomMessage(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = ""

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"configName": "cfg",
			"message":    "queued",
			"status":     "accepted",
			"versions":   []string{"v1"},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.NoError(t, err)
}

func TestVmconfigDeleteCommandRunEDeleteAllMultiStatusSuccess(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = ""

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"configName": "cfg",
			"deletedVersions": []map[string]any{
				{"version": "v1.0.0", "statusCode": 200, "message": "ok"},
				{"version": "v1.1.0", "statusCode": 200, "message": "ok"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.NoError(t, err)
}

func TestVmconfigDeleteCommandRunEDeleteAllMultiStatusQueuedAccepted(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = ""

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"configName": "cfg",
			"deletedVersions": []map[string]any{
				{"version": "v1.0.0", "statusCode": http.StatusAccepted, "message": "Deletion enqueued"},
				{"version": "v1.0.1", "statusCode": http.StatusAccepted, "message": "Deletion enqueued"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.NoError(t, err)
}

func TestVmconfigDeleteCommandRunEDeleteAllMultiStatusError(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = ""

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"configName": "cfg",
			"deletedVersions": []map[string]any{
				{"version": "v1.0.0", "statusCode": 200, "message": "ok"},
				{"version": "v1.1.0", "statusCode": 500, "message": "failed"},
			},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.EqualError(t, err, "errors occurred during deletion")
}

func TestVmconfigDeleteCommandRunEDeleteVersionApiError(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = "v1.0.0"

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg/v1.0.0", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "version delete failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.EqualError(t, err, "version delete failed")
}

func TestVmconfigDeleteCommandRunEDeleteVersionAcceptedDefaultMessage(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = "v1.0.0"

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg/v1.0.0", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"configName": "cfg",
			"status":     "accepted",
			"version":    "v1.0.0",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.NoError(t, err)
}

func TestVmconfigDeleteCommandRunEDeleteVersionAcceptedCustomMessage(t *testing.T) {
	originalVersion := vmConfigDeleteVersion
	t.Cleanup(func() {
		vmConfigDeleteVersion = originalVersion
	})
	vmConfigDeleteVersion = "v1.0.0"

	serverURL := "http://127.0.0.1/project/api"
	setupDeleteCommandConfigAndAuth(t, serverURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/cfg/v1.0.0", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"configName": "cfg",
			"message":    "queued",
			"status":     "accepted",
			"version":    "v1.0.0",
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigDeleteCmd.RunE(vmconfigDeleteCmd, []string{"cfg"})
	require.NoError(t, err)
}

func TestVmconfigListCommandRunEArgumentValidation(t *testing.T) {
	err := runVMConfigList(vmconfigListCmd, []string{"one", "two"})
	require.EqualError(t, err, "expected maximum one argument, got 2")
}

func TestVmconfigListCommandRunEArgumentValidationUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return errors.New("usage failed") })
	err := runVMConfigList(cmd, []string{"one", "two"})
	require.EqualError(t, err, "usage failed")
}

func TestVmconfigListOutputFlagCompletion(t *testing.T) {
	completion, ok := vmconfigListCmd.GetFlagCompletionFunc("output")
	require.True(t, ok)

	completions, directive := completion(vmconfigListCmd, []string{}, "")
	require.Equal(t, []string{"table", "json"}, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmconfigListValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := vmconfigListCmd.ValidArgsFunction(vmconfigListCmd, []string{}, "cfg")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmconfigListValidArgsFunctionWithArgs(t *testing.T) {
	completions, directive := vmconfigListCmd.ValidArgsFunction(vmconfigListCmd, []string{"already"}, "cfg")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmconfigListRunEApiClientCreationError(t *testing.T) {
	origOutput := vmConfigOutputFormat
	origAll := vmConfigShowAllVersions
	t.Cleanup(func() {
		vmConfigOutputFormat = origOutput
		vmConfigShowAllVersions = origAll
	})
	vmConfigOutputFormat = "table"
	vmConfigShowAllVersions = false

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

	err := runVMConfigList(vmconfigListCmd, []string{})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmconfigListRunEListError(t *testing.T) {
	origOutput := vmConfigOutputFormat
	origAll := vmConfigShowAllVersions
	t.Cleanup(func() {
		vmConfigOutputFormat = origOutput
		vmConfigShowAllVersions = origAll
	})
	vmConfigOutputFormat = "table"
	vmConfigShowAllVersions = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "list failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := runVMConfigList(vmconfigListCmd, []string{})
	require.EqualError(t, err, "failed to list VM configs: list failed")
}

func TestVmconfigListRunEShowAllJsonSuccess(t *testing.T) {
	origOutput := vmConfigOutputFormat
	origAll := vmConfigShowAllVersions
	t.Cleanup(func() {
		vmConfigOutputFormat = origOutput
		vmConfigShowAllVersions = origAll
	})
	vmConfigOutputFormat = "json"
	vmConfigShowAllVersions = true

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	name := "cfg"
	valid := true
	invalid := false
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"configName": nil, "versions": []map[string]any{}},
			{"configName": "other", "versions": []map[string]any{{"version": "9.9.9"}}},
			{"configName": name, "instanceType": "t3.large", "imageId": "ami-1", "versions": []map[string]any{{"version": "1.0.0", "validationStatus": valid}, {"version": "1.1.0", "validationStatus": invalid}}},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := runVMConfigList(vmconfigListCmd, []string{"cfg"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "\"configName\": \"cfg\"")
	require.Contains(t, output, "\"version\": \"1.0.0\"")
	require.Contains(t, output, "\"version\": \"1.1.0\"")
}

func TestVmconfigListRunELatestVersionError(t *testing.T) {
	origOutput := vmConfigOutputFormat
	origAll := vmConfigShowAllVersions
	t.Cleanup(func() {
		vmConfigOutputFormat = origOutput
		vmConfigShowAllVersions = origAll
	})
	vmConfigOutputFormat = "table"
	vmConfigShowAllVersions = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"configName": "cfg", "versions": []map[string]any{}},
		}))
	})
	startVecuAPI8443Server(t, mux)

	err := runVMConfigList(vmconfigListCmd, []string{"cfg"})
	require.EqualError(t, err, "no versions found for VM configuration \"cfg\"")
}

func TestVmconfigListRunELatestVersionSuccessTable(t *testing.T) {
	origOutput := vmConfigOutputFormat
	origAll := vmConfigShowAllVersions
	t.Cleanup(func() {
		vmConfigOutputFormat = origOutput
		vmConfigShowAllVersions = origAll
	})
	vmConfigOutputFormat = "table"
	vmConfigShowAllVersions = false

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	valid := true
	invalid := false
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"configName": "cfg", "instanceType": "t3.large", "imageId": "ami-1", "versions": []map[string]any{{"version": "1.0.0", "validationStatus": invalid}, {"version": "1.2.0", "validationStatus": valid}, {"version": "1.1.0"}}},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := runVMConfigList(vmconfigListCmd, []string{"cfg"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "NAME")
	require.Contains(t, output, "cfg")
	require.Contains(t, output, "1.2.0")
	require.Contains(t, output, "valid")
}

func TestVmconfigResourcesCommandRunEArgumentValidation(t *testing.T) {
	err := vmconfigResourcesCmd.RunE(vmconfigResourcesCmd, []string{"one"})
	require.EqualError(t, err, "expected no arguments, got 1")
}

func TestVmconfigResourcesCommandRunEArgumentValidationUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return errors.New("usage failed") })
	err := vmconfigResourcesCmd.RunE(cmd, []string{"one"})
	require.EqualError(t, err, "usage failed")
}

func TestVmconfigResourcesOutputFlagCompletion(t *testing.T) {
	completion, ok := vmconfigResourcesCmd.GetFlagCompletionFunc("output")
	require.True(t, ok)

	completions, directive := completion(vmconfigResourcesCmd, []string{}, "")
	require.Equal(t, []string{"table", "json"}, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestVmconfigResourcesCommandRunEApiClientCreationError(t *testing.T) {
	originalOutput := vmConfigResourcesOutputFormat
	t.Cleanup(func() { vmConfigResourcesOutputFormat = originalOutput })
	vmConfigResourcesOutputFormat = "table"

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

	err := vmconfigResourcesCmd.RunE(vmconfigResourcesCmd, []string{})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmconfigResourcesCommandRunEGetResourcesError(t *testing.T) {
	originalOutput := vmConfigResourcesOutputFormat
	t.Cleanup(func() { vmConfigResourcesOutputFormat = originalOutput })
	vmConfigResourcesOutputFormat = "table"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/resources", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "resources failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmconfigResourcesCmd.RunE(vmconfigResourcesCmd, []string{})
	require.EqualError(t, err, "resources failed")
}

func TestVmconfigResourcesCommandRunESuccess(t *testing.T) {
	originalOutput := vmConfigResourcesOutputFormat
	t.Cleanup(func() { vmConfigResourcesOutputFormat = originalOutput })
	vmConfigResourcesOutputFormat = "table"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/resources", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"images":         []map[string]any{{"id": "ami-1", "name": "image-1", "description": "desc"}},
			"instanceTypes":  []map[string]any{{"id": "t3.large", "description": "instance"}},
			"ebsVolumeTypes": []map[string]any{{"id": "gp3", "description": "ebs"}},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vmconfigResourcesCmd.RunE(vmconfigResourcesCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "IMAGES")
	require.Contains(t, output, "ami-1")
	require.Contains(t, output, "INSTANCE_TYPES")
	require.Contains(t, output, "t3.large")
	require.Contains(t, output, "EBS_VOLUME_TYPES")
	require.Contains(t, output, "gp3")
}

func TestGetLatestVmConfigAsList(t *testing.T) {
	name := api.ConfigName("cfg")
	otherName := api.ConfigName("other")
	instanceType := "t3.large"
	imageID := "ami-0123456789abcdef0"
	valid := true
	invalid := false

	list := api.ListVMConfigResponse{
		{
			ConfigName:   &name,
			InstanceType: &instanceType,
			ImageId:      &imageID,
			Versions: &[]api.VMConfigVersionInfo{
				{Version: "1.0.0", ValidationStatus: &invalid},
				{Version: "1.2.0", ValidationStatus: &valid},
			},
		},
	}

	latest, err := getLatestVmConfigAsList(list, &name)
	require.NoError(t, err)
	require.Len(t, *latest, 1)
	require.NotNil(t, (*latest)[0].Versions)
	require.Len(t, *(*latest)[0].Versions, 1)
	require.Equal(t, "1.2.0", (*(*latest)[0].Versions)[0].Version)

	emptyVersions := api.ListVMConfigResponse{{ConfigName: &name, Versions: &[]api.VMConfigVersionInfo{}}}
	_, err = getLatestVmConfigAsList(emptyVersions, &name)
	require.Error(t, err)

	_, err = getLatestVmConfigAsList(list, &otherName)
	require.Error(t, err)
}

func TestPrintVMConfigList(t *testing.T) {
	require.NoError(t, printVMConfigList(api.ListVMConfigResponse{}, "table"))
	require.NoError(t, printVMConfigList(api.ListVMConfigResponse{}, "json"))
	require.Error(t, printVMConfigList(api.ListVMConfigResponse{}, "yaml"))
}

func TestPrintVMConfigListTableValidationStates(t *testing.T) {
	name := api.ConfigName("cfg")
	instanceType := "t3.large"
	imageID := "ami-1"
	valid := true
	invalid := false

	configs := api.ListVMConfigResponse{
		{ConfigName: &name, InstanceType: &instanceType, ImageId: &imageID, Versions: &[]api.VMConfigVersionInfo{{Version: "1.0.0", ValidationStatus: &valid}, {Version: "1.1.0", ValidationStatus: &invalid}, {Version: "1.2.0"}}},
		{ConfigName: &name, Versions: nil},
	}

	output := captureStdout(t, func() {
		require.NoError(t, printVMConfigList(configs, "table"))
	})
	require.True(t, strings.Contains(output, "valid"))
	require.True(t, strings.Contains(output, "invalid"))
	require.True(t, strings.Contains(output, "pending"))
}

func TestPrintVMConfigListJSONMarshalError(t *testing.T) {
	originalMarshal := vmConfigListMarshalIndent
	t.Cleanup(func() { vmConfigListMarshalIndent = originalMarshal })
	vmConfigListMarshalIndent = func(v any, prefix, indent string) ([]byte, error) {
		return nil, errors.New("marshal failed")
	}

	err := printVMConfigList(api.ListVMConfigResponse{}, "json")
	require.EqualError(t, err, "marshal failed")
}

func TestPrintVmConfigResources(t *testing.T) {
	resources := &api.ListVMConfigResourcesResponse{}

	require.NoError(t, printVmConfigResources(resources, "table"))
	require.NoError(t, printVmConfigResources(resources, "json"))
	require.Error(t, printVmConfigResources(resources, "yaml"))
}

func TestPrintVmConfigResourcesTableAndJSONBranches(t *testing.T) {
	resources := &api.ListVMConfigResourcesResponse{
		Images: []struct {
			Description *string `json:"description,omitempty"`
			Id          *string `json:"id,omitempty"`
			Name        *string `json:"name,omitempty"`
		}{
			{Id: nil, Name: nil, Description: nil},
		},
		InstanceTypes: []struct {
			Description *string `json:"description,omitempty"`
			Id          *string `json:"id,omitempty"`
		}{
			{Id: nil, Description: nil},
		},
		EbsVolumeTypes: []struct {
			Description *string `json:"description,omitempty"`
			Id          *string `json:"id,omitempty"`
		}{
			{Id: nil, Description: nil},
		},
	}

	tableOutput := captureStdout(t, func() {
		require.NoError(t, printVmConfigResources(resources, "table"))
	})
	require.Contains(t, tableOutput, "IMAGES")
	require.Contains(t, tableOutput, "INSTANCE_TYPES")
	require.Contains(t, tableOutput, "EBS_VOLUME_TYPES")

	jsonOutput := captureStdout(t, func() {
		require.NoError(t, printVmConfigResources(resources, "json"))
	})
	require.Contains(t, jsonOutput, "images")
}

func TestPrintVmConfigResourcesJSONMarshalError(t *testing.T) {
	originalMarshal := vmConfigResourcesMarshalIndent
	t.Cleanup(func() { vmConfigResourcesMarshalIndent = originalMarshal })
	vmConfigResourcesMarshalIndent = func(v any, prefix, indent string) ([]byte, error) {
		return nil, errors.New("marshal failed")
	}

	err := printVmConfigResources(&api.ListVMConfigResourcesResponse{}, "json")
	require.EqualError(t, err, "marshal failed")
}

func TestSafeString(t *testing.T) {
	require.Equal(t, "", safeString(nil))

	value := "abc"
	require.Equal(t, "abc", safeString(&value))
}

func TestVmConfigCreateCommandFlags(t *testing.T) {
	versionFlag := vmConfigCreateCmd.Flags().Lookup("version")
	require.NotNil(t, versionFlag)

	fileFlag := vmConfigCreateCmd.Flags().Lookup("file")
	require.NotNil(t, fileFlag)

	requiredFlags := vmConfigCreateCmd.Flags().Lookup("file").Annotations
	require.NotNil(t, requiredFlags)
}

func TestVmConfigCreateCommandRunEArgumentValidation(t *testing.T) {
	err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{})
	require.EqualError(t, err, "expected exactly one argument, got 0")

	err = vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"one", "two"})
	require.EqualError(t, err, "expected exactly one argument, got 2")
}

func TestVmConfigUpdateCommandRunEArgumentValidation(t *testing.T) {
	err := vmConfigUpdateCmd.RunE(vmConfigUpdateCmd, []string{})
	require.EqualError(t, err, "expected exactly one argument, got 0")

	err = vmConfigUpdateCmd.RunE(vmConfigUpdateCmd, []string{"one", "two"})
	require.EqualError(t, err, "expected exactly one argument, got 2")
}

func TestVmConfigUpdateCommandRunEArgumentValidationUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return errors.New("usage failed") })
	err := vmConfigUpdateCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestLoadVmConfigCreateRequestSuccess(t *testing.T) {
	tempDir := t.TempDir()
	requestPath := filepath.Join(tempDir, "vmconfig.yaml")
	requestContent := []byte("imageId: ami-test\ninstanceType: t3.large\nblockDeviceMappings:\n  - deviceName: /dev/sda1\n    ebs:\n      volumeSize: 120\n      volumeType: gp3\n")
	require.NoError(t, os.WriteFile(requestPath, requestContent, 0o644))

	request, err := loadVmConfigCreateRequest(requestPath)
	require.NoError(t, err)
	require.Equal(t, "ami-test", request.ImageId)
	require.Equal(t, "t3.large", request.InstanceType)
	require.Len(t, request.BlockDeviceMappings, 1)
	require.Equal(t, "/dev/sda1", request.BlockDeviceMappings[0].DeviceName)
	require.Equal(t, 120, request.BlockDeviceMappings[0].Ebs.VolumeSize)
	require.Equal(t, "gp3", string(request.BlockDeviceMappings[0].Ebs.VolumeType))
}

func TestLoadVmConfigCreateRequestReadError(t *testing.T) {
	_, err := loadVmConfigCreateRequest("/path/does/not/exist.yaml")
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to read VM config request file")
}

func TestLoadVmConfigCreateRequestParseError(t *testing.T) {
	tempDir := t.TempDir()
	requestPath := filepath.Join(tempDir, "vmconfig.yaml")
	require.NoError(t, os.WriteFile(requestPath, []byte("imageId: ["), 0o644))

	_, err := loadVmConfigCreateRequest(requestPath)
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to parse VM config request")
}

func TestVmConfigCreateCommandRunENoConfig(t *testing.T) {
	originalFile := createVmConfigRequestFile
	originalVersion := createVmConfigRequestVersion
	t.Cleanup(func() {
		createVmConfigRequestFile = originalFile
		createVmConfigRequestVersion = originalVersion
	})

	t.Setenv("HOME", t.TempDir())
	tempDir := t.TempDir()
	requestPath := filepath.Join(tempDir, "vmconfig.yaml")
	requestContent := []byte("imageId: ami-test\ninstanceType: t3.large\nblockDeviceMappings:\n  - deviceName: /dev/sda1\n    ebs:\n      volumeSize: 120\n      volumeType: gp3\n")
	require.NoError(t, os.WriteFile(requestPath, requestContent, 0o644))

	createVmConfigRequestFile = requestPath
	createVmConfigRequestVersion = "v1.0.0"

	err := vmConfigCreateCmd.RunE(vmConfigCreateCmd, []string{"my-vm-config"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmConfigUpdateCommandRunENoConfig(t *testing.T) {
	originalFile := updateVmConfigRequestFile
	originalVersion := updateVmConfigRequestVersion
	t.Cleanup(func() {
		updateVmConfigRequestFile = originalFile
		updateVmConfigRequestVersion = originalVersion
	})

	t.Setenv("HOME", t.TempDir())
	tempDir := t.TempDir()
	requestPath := filepath.Join(tempDir, "vmconfig.yaml")
	requestContent := []byte("imageId: ami-test\ninstanceType: t3.large\nblockDeviceMappings:\n  - deviceName: /dev/sda1\n    ebs:\n      volumeSize: 120\n      volumeType: gp3\n")
	require.NoError(t, os.WriteFile(requestPath, requestContent, 0o644))

	updateVmConfigRequestFile = requestPath
	updateVmConfigRequestVersion = "v1.1.0"

	err := vmConfigUpdateCmd.RunE(vmConfigUpdateCmd, []string{"my-vm-config"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestVmConfigUpdateCommandRunELoadRequestError(t *testing.T) {
	originalFile := updateVmConfigRequestFile
	originalVersion := updateVmConfigRequestVersion
	t.Cleanup(func() {
		updateVmConfigRequestFile = originalFile
		updateVmConfigRequestVersion = originalVersion
	})

	updateVmConfigRequestFile = "/path/does/not/exist.yaml"
	updateVmConfigRequestVersion = "v1.1.0"

	err := vmConfigUpdateCmd.RunE(vmConfigUpdateCmd, []string{"my-vm-config"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to read VM config request file")
}

func TestVmConfigUpdateCommandRunEApiClientCreationError(t *testing.T) {
	originalFile := updateVmConfigRequestFile
	originalVersion := updateVmConfigRequestVersion
	t.Cleanup(func() {
		updateVmConfigRequestFile = originalFile
		updateVmConfigRequestVersion = originalVersion
	})

	t.Setenv("HOME", t.TempDir())
	requestPath := filepath.Join(t.TempDir(), "vmconfig.yaml")
	require.NoError(t, os.WriteFile(requestPath, []byte("imageId: ami-test\ninstanceType: t3.large\nblockDeviceMappings:\n  - deviceName: /dev/sda1\n    ebs:\n      volumeSize: 120\n      volumeType: gp3\n"), 0o644))

	updateVmConfigRequestFile = requestPath
	updateVmConfigRequestVersion = "v1.1.0"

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

	err := vmConfigUpdateCmd.RunE(vmConfigUpdateCmd, []string{"my-vm-config"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestVmConfigUpdateCommandRunEUpdateError(t *testing.T) {
	originalFile := updateVmConfigRequestFile
	originalVersion := updateVmConfigRequestVersion
	t.Cleanup(func() {
		updateVmConfigRequestFile = originalFile
		updateVmConfigRequestVersion = originalVersion
	})

	requestPath := filepath.Join(t.TempDir(), "vmconfig.yaml")
	require.NoError(t, os.WriteFile(requestPath, []byte("imageId: ami-test\ninstanceType: t3.large\nblockDeviceMappings:\n  - deviceName: /dev/sda1\n    ebs:\n      volumeSize: 120\n      volumeType: gp3\n"), 0o644))
	updateVmConfigRequestFile = requestPath
	updateVmConfigRequestVersion = "v1.1.0"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/my-vm-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "v1.1.0", r.URL.Query().Get("version"))
		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, "ami-test", requestBody["imageId"])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "update failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := vmConfigUpdateCmd.RunE(vmConfigUpdateCmd, []string{"my-vm-config"})
	require.EqualError(t, err, "update failed")
}

func TestVmConfigUpdateCommandRunESuccess(t *testing.T) {
	originalFile := updateVmConfigRequestFile
	originalVersion := updateVmConfigRequestVersion
	t.Cleanup(func() {
		updateVmConfigRequestFile = originalFile
		updateVmConfigRequestVersion = originalVersion
	})

	requestPath := filepath.Join(t.TempDir(), "vmconfig.yaml")
	require.NoError(t, os.WriteFile(requestPath, []byte("imageId: ami-test\ninstanceType: t3.large\nblockDeviceMappings:\n  - deviceName: /dev/sda1\n    ebs:\n      volumeSize: 120\n      volumeType: gp3\n"), 0o644))
	updateVmConfigRequestFile = requestPath
	updateVmConfigRequestVersion = "v1.1.0"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vm-config/my-vm-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "v1.1.0", r.URL.Query().Get("version"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := vmConfigUpdateCmd.RunE(vmConfigUpdateCmd, []string{"my-vm-config"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "✅ UPDATE VM configuration successful")
}
