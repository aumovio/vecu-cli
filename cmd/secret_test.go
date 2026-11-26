/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecretCommandsMetadata(t *testing.T) {
	require.Equal(t, "secret", secretCmd.Use)
	require.NotEmpty(t, secretCmd.Short)

	require.Equal(t, "create <secretName>", secretCreateCmd.Use)
	require.Equal(t, "delete <secretName>", secretDeleteCmd.Use)
	require.Equal(t, "list", secretListCmd.Use)
	require.Equal(t, "update <secretName>", secretUpdateCmd.Use)
}

func TestSecretCommandsWiring(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), secretCmd)
	require.Contains(t, secretCmd.Commands(), secretCreateCmd)
	require.Contains(t, secretCmd.Commands(), secretDeleteCmd)
	require.Contains(t, secretCmd.Commands(), secretListCmd)
	require.Contains(t, secretCmd.Commands(), secretUpdateCmd)
}

func TestSecretCommandFlags(t *testing.T) {
	require.NotNil(t, secretCreateCmd.Flags().Lookup("registry-url"))
	require.NotNil(t, secretCreateCmd.Flags().Lookup("registry-username"))
	require.NotNil(t, secretCreateCmd.Flags().Lookup("registry-password"))

	outputFlag := secretListCmd.Flags().Lookup("output")
	require.NotNil(t, outputFlag)
	require.Equal(t, "o", outputFlag.Shorthand)
	require.Equal(t, "table", outputFlag.DefValue)

	require.NotNil(t, secretUpdateCmd.Flags().Lookup("registry-url"))
	require.NotNil(t, secretUpdateCmd.Flags().Lookup("registry-username"))
	require.NotNil(t, secretUpdateCmd.Flags().Lookup("registry-password"))
}

func TestPrintSecretList(t *testing.T) {
	require.NoError(t, printSecretList(api.ListSecretResponse{}, "table"))
	require.NoError(t, printSecretList(api.ListSecretResponse{}, "json"))
	require.Error(t, printSecretList(api.ListSecretResponse{}, "xml"))
}

func TestSecretDeleteRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{}, wantErr: "expected exactly one argument, got 0"},
		{name: "two arguments", args: []string{"s1", "s2"}, wantErr: "expected exactly one argument, got 2"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := secretDeleteCmd.RunE(secretDeleteCmd, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestSecretDeleteRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := secretDeleteCmd.RunE(secretDeleteCmd, []string{"my-secret"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestSecretDeleteRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return assert.AnError })
	err := secretDeleteCmd.RunE(cmd, []string{})
	require.EqualError(t, err, assert.AnError.Error())
}

func TestSecretDeleteValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := secretDeleteCmd.ValidArgsFunction(secretDeleteCmd, []string{}, "my")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestSecretDeleteRunEApiClientCreationError(t *testing.T) {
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

	err := secretDeleteCmd.RunE(secretDeleteCmd, []string{"my-secret"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestSecretDeleteRunEDeleteError(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, "my-secret", requestBody["secretName"])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "delete secret failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := secretDeleteCmd.RunE(secretDeleteCmd, []string{"my-secret"})
	require.EqualError(t, err, "delete secret failed")
}

func TestSecretDeleteRunESuccess(t *testing.T) {
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, "my-secret", requestBody["secretName"])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := secretDeleteCmd.RunE(secretDeleteCmd, []string{"my-secret"})
		require.NoError(t, err)
	})
	require.Equal(t, "✅ DELETE secret my-secret successful\n", output)
}

func TestSecretCreateRunEArgumentValidation(t *testing.T) {
	err := secretCreateCmd.RunE(secretCreateCmd, []string{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected exactly one argument, got 0")

	err = secretCreateCmd.RunE(secretCreateCmd, []string{"s1", "s2"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected exactly one argument, got 2")
}

func TestSecretCreateRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := secretCreateCmd.RunE(secretCreateCmd, []string{"my-secret"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestSecretCreateRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return assert.AnError })
	err := secretCreateCmd.RunE(cmd, []string{})
	require.EqualError(t, err, assert.AnError.Error())
}

func TestSecretCreateRunEApiClientCreationError(t *testing.T) {
	origURL := secretRegistryURL
	origUser := secretRegistryUsername
	origPass := secretRegistryPassword
	t.Cleanup(func() {
		secretRegistryURL = origURL
		secretRegistryUsername = origUser
		secretRegistryPassword = origPass
	})
	secretRegistryURL = "my.example.registry.cloud"
	secretRegistryUsername = "uia12345"
	secretRegistryPassword = "ExamplePassword123!"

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

	err := secretCreateCmd.RunE(secretCreateCmd, []string{"my-secret"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestSecretCreateRunECreateError(t *testing.T) {
	origURL := secretRegistryURL
	origUser := secretRegistryUsername
	origPass := secretRegistryPassword
	t.Cleanup(func() {
		secretRegistryURL = origURL
		secretRegistryUsername = origUser
		secretRegistryPassword = origPass
	})
	secretRegistryURL = "my.example.registry.cloud"
	secretRegistryUsername = "uia12345"
	secretRegistryPassword = "ExamplePassword123!"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, "my-secret", requestBody["secretName"])
		require.Equal(t, "my.example.registry.cloud", requestBody["registryUrl"])
		require.Equal(t, "uia12345", requestBody["registryUsername"])
		require.Equal(t, "ExamplePassword123!", requestBody["registryPassword"])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "create secret failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := secretCreateCmd.RunE(secretCreateCmd, []string{"my-secret"})
	require.EqualError(t, err, "create secret failed")
}

func TestSecretCreateRunESuccess(t *testing.T) {
	origURL := secretRegistryURL
	origUser := secretRegistryUsername
	origPass := secretRegistryPassword
	t.Cleanup(func() {
		secretRegistryURL = origURL
		secretRegistryUsername = origUser
		secretRegistryPassword = origPass
	})
	secretRegistryURL = "my.example.registry.cloud"
	secretRegistryUsername = "uia12345"
	secretRegistryPassword = "ExamplePassword123!"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, "my-secret", requestBody["secretName"])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "secret created"}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := secretCreateCmd.RunE(secretCreateCmd, []string{"my-secret"})
		require.NoError(t, err)
	})
	require.Equal(t, "secret created\n✅ CREATE secret successful\n", output)
}

func TestSecretUpdateRunEArgumentValidation(t *testing.T) {
	err := secretUpdateCmd.RunE(secretUpdateCmd, []string{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected exactly one argument, got 0")

	err = secretUpdateCmd.RunE(secretUpdateCmd, []string{"s1", "s2"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected exactly one argument, got 2")
}

func TestSecretUpdateRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := secretUpdateCmd.RunE(secretUpdateCmd, []string{"my-secret"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestSecretUpdateRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return assert.AnError })
	err := secretUpdateCmd.RunE(cmd, []string{})
	require.EqualError(t, err, assert.AnError.Error())
}

func TestSecretUpdateValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := secretUpdateCmd.ValidArgsFunction(secretUpdateCmd, []string{}, "my")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestSecretUpdateRunEApiClientCreationError(t *testing.T) {
	origURL := secretUpdateRegistryURL
	origUser := secretUpdateRegistryUsername
	origPass := secretUpdateRegistryPassword
	t.Cleanup(func() {
		secretUpdateRegistryURL = origURL
		secretUpdateRegistryUsername = origUser
		secretUpdateRegistryPassword = origPass
	})
	secretUpdateRegistryURL = "my.example.registry.cloud"
	secretUpdateRegistryUsername = "uia12345"
	secretUpdateRegistryPassword = "NewPassword456!"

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

	err := secretUpdateCmd.RunE(secretUpdateCmd, []string{"my-secret"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestSecretUpdateRunEUpdateError(t *testing.T) {
	origURL := secretUpdateRegistryURL
	origUser := secretUpdateRegistryUsername
	origPass := secretUpdateRegistryPassword
	t.Cleanup(func() {
		secretUpdateRegistryURL = origURL
		secretUpdateRegistryUsername = origUser
		secretUpdateRegistryPassword = origPass
	})
	secretUpdateRegistryURL = "my.example.registry.cloud"
	secretUpdateRegistryUsername = "uia12345"
	secretUpdateRegistryPassword = "NewPassword456!"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, "my-secret", requestBody["secretName"])
		require.Equal(t, "my.example.registry.cloud", requestBody["registryUrl"])
		require.Equal(t, "uia12345", requestBody["registryUsername"])
		require.Equal(t, "NewPassword456!", requestBody["registryPassword"])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "update secret failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := secretUpdateCmd.RunE(secretUpdateCmd, []string{"my-secret"})
	require.EqualError(t, err, "update secret failed")
}

func TestSecretUpdateRunESuccess(t *testing.T) {
	origURL := secretUpdateRegistryURL
	origUser := secretUpdateRegistryUsername
	origPass := secretUpdateRegistryPassword
	t.Cleanup(func() {
		secretUpdateRegistryURL = origURL
		secretUpdateRegistryUsername = origUser
		secretUpdateRegistryPassword = origPass
	})
	secretUpdateRegistryURL = "my.example.registry.cloud"
	secretUpdateRegistryUsername = "uia12345"
	secretUpdateRegistryPassword = "NewPassword456!"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/secret", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		var requestBody map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
		require.Equal(t, "my-secret", requestBody["secretName"])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "secret updated"}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := secretUpdateCmd.RunE(secretUpdateCmd, []string{"my-secret"})
		require.NoError(t, err)
	})
	require.Equal(t, "secret updated\n✅ UPDATE secret successful\n", output)
}

func TestSecretListRunEArgumentValidation(t *testing.T) {
	err := secretListCmd.RunE(secretListCmd, []string{"unexpected"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected no arguments, got 1")
}

func TestSecretListRunENoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := secretListCmd.RunE(secretListCmd, []string{})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestSecretDeleteValidArgsFunctionWithArgs(t *testing.T) {
	completions, directive := secretDeleteCmd.ValidArgsFunction(secretDeleteCmd, []string{"already-present"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestSecretUpdateValidArgsFunctionWithArgs(t *testing.T) {
	completions, directive := secretUpdateCmd.ValidArgsFunction(secretUpdateCmd, []string{"already-present"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
