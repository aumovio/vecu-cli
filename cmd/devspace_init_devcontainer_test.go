/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func chdirForTest(t *testing.T) string {
	t.Helper()
	originalDir, err := os.Getwd()
	require.NoError(t, err)

	workDir := t.TempDir()
	require.NoError(t, os.Chdir(workDir))
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(originalDir))
	})

	return workDir
}

func resetVecuFlagChanged(t *testing.T) {
	t.Helper()
	flag := initDevcontainerCmd.Flags().Lookup("vecu")
	require.NotNil(t, flag)

	vecu = ""
	require.NoError(t, initDevcontainerCmd.Flags().Set("vecu", ""))
	flag.Changed = false
}

func TestInitDevcontainerValidArgsFunctionWithAlreadyProvidedArg(t *testing.T) {
	completions, directive := initDevcontainerCmd.ValidArgsFunction(initDevcontainerCmd, []string{"already-present"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestInitDevcontainerValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := initDevcontainerCmd.ValidArgsFunction(initDevcontainerCmd, []string{}, "cfg")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestInitDevcontainerCommandMetadata(t *testing.T) {
	require.Contains(t, initDevcontainerCmd.Use, "devcontainer")
	require.NotEmpty(t, initDevcontainerCmd.Short)
}

func TestInitDevcontainerCommandWiring(t *testing.T) {
	require.Contains(t, initCmd.Commands(), initDevcontainerCmd)
}

func TestInitDevcontainerCommandFlag(t *testing.T) {
	vecuFlag := initDevcontainerCmd.Flags().Lookup("vecu")
	require.NotNil(t, vecuFlag)
	require.Equal(t, "", vecuFlag.DefValue)
}

func TestInitDevcontainerVecuFlagCompletionRegistered(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completion, ok := initDevcontainerCmd.GetFlagCompletionFunc("vecu")
	require.True(t, ok)

	completions, directive := completion(initDevcontainerCmd, nil, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestInitDevcontainerRunEWhenDevspaceFileAlreadyExists(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	workDir := chdirForTest(t)

	err := os.WriteFile(filepath.Join(workDir, "devspace.yaml"), []byte("existing"), 0644)
	require.NoError(t, err)

	err = initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"dev_linux_ad_cockpit_hpc"})
	require.EqualError(t, err, "devspace.yaml file already exists")
}

func TestInitDevcontainerRunEWithoutConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	resetVecuFlagChanged(t)

	err := initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"dev_linux_ad_cockpit_hpc"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestInitDevcontainerRunENoCurrentProjectSelected(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	resetVecuFlagChanged(t)

	err := config.SaveConfig(&config.Config{})
	require.NoError(t, err)

	err = initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"dev_linux_ad_cockpit_hpc"})
	require.EqualError(t, err, config.ErrNoVecuProjectSelected.Error())
}

func TestInitDevcontainerRunEWithMalformedServerURL(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	resetVecuFlagChanged(t)

	err := config.SaveConfig(&config.Config{
		CurrentProject: config.NewVecuProject("https://dev.example.com"),
	})
	require.NoError(t, err)

	err = initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"dev_linux_ad_cockpit_hpc"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "expected url format https://<domainname>/<project-id>/api")
}

func TestInitDevcontainerRunENeitherConfigNorVecu(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	resetVecuFlagChanged(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	err := initDevcontainerCmd.RunE(initDevcontainerCmd, []string{})
	require.EqualError(t, err, "either provide a single positional argument representing vecuConfig, or use the --vecu flag to specify a aux vECU name — but not both")
}

func TestInitDevcontainerRunEPositionalArgWithVecuFlag(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	err := initDevcontainerCmd.RunE(cmd, []string{"cfg"})
	require.EqualError(t, err, "the --vecu flag is not supported when a positional argument (representing vecuConfig) is provided")
}

func TestInitDevcontainerRunEGetVecuConfigError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalVecu := vecu
	t.Cleanup(func() {
		vecu = originalVecu
	})
	vecu = "my-vecu"

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/my-vecu", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "vecu not found"}))
	})
	startVecuAPI8443Server(t, mux)

	err := initDevcontainerCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "vecu not found")
}

func TestInitDevcontainerRunEGetLatestVersionError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	resetVecuFlagChanged(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "list failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"cfg"})
	require.EqualError(t, err, "list failed")
}

func TestInitDevcontainerRunEGetConfigFileError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	resetVecuFlagChanged(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"configName": "cfg",
			"versions":   []map[string]any{{"version": "1.2.0"}},
		}}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "config fetch failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"cfg"})
	require.EqualError(t, err, "config fetch failed")
}

func TestInitDevcontainerRunEInvalidConfigData(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	resetVecuFlagChanged(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"configName": "cfg",
			"versions":   []map[string]any{{"version": "1.2.0"}},
		}}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "1.2.0", r.URL.Query().Get("version"))
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("partitions: ["))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	err := initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"cfg"})
	require.Error(t, err)
}

func TestInitDevcontainerRunEPositionalSuccessCreatesFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	oldWd, err := os.Getwd()
	require.NoError(t, err)
	baseDir := t.TempDir()
	workDir := filepath.Join(baseDir, "verylongfoldername123")
	require.NoError(t, os.MkdirAll(workDir, 0o755))
	require.NoError(t, os.Chdir(workDir))
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
	})
	resetVecuFlagChanged(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"configName": "cfg",
			"versions":   []map[string]any{{"version": "1.0.0"}, {"version": "1.2.0"}},
		}}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "1.2.0", r.URL.Query().Get("version"))
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("partitions:\n  - partitionName: androidstudio\n    partitionType: android\n"))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	err = initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"cfg"})
	require.NoError(t, err)

	out, err := os.ReadFile("devspace.yaml")
	require.NoError(t, err)
	require.Contains(t, string(out), "name: vecu-aux-verylongfo")
	require.Contains(t, string(out), "--config cfg --version 1.2.0")
	require.Contains(t, string(out), "./:${WORKSPACE}/application")
	require.Contains(t, string(out), "port: 14500")
}

func TestInitDevcontainerRunEVecuFlagSuccessCreatesFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalVecu := vecu
	t.Cleanup(func() {
		vecu = originalVecu
	})
	vecu = "my-vecu"

	cmd := &cobra.Command{}
	cmd.Flags().String("vecu", "", "")
	require.NoError(t, cmd.Flags().Set("vecu", "my-vecu"))

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/my-vecu", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		cfgName := "cfg"
		displayName := api.DisplayName("my-vecu")
		vecuID := api.VecuId("id-1")
		state := api.VECUState{}
		require.NoError(t, state.FromINACTIVE(api.INACTIVE{}))
		require.NoError(t, json.NewEncoder(w).Encode(api.VECUStatusResponse{
			DisplayName: displayName,
			VecuId:      vecuID,
			State:       state,
			Configuration: &struct {
				ConfigName   *string              `json:"configName,omitempty"`
				InstanceType *string              `json:"instanceType,omitempty"`
				Partitions   *[]api.PartitionName `json:"partitions,omitempty"`
				Version      *string              `json:"version,omitempty"`
			}{ConfigName: &cfgName},
		}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"configName": "cfg",
			"versions":   []map[string]any{{"version": "2.0.0"}},
		}}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "2.0.0", r.URL.Query().Get("version"))
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("partitions:\n  - partitionName: linux\n    partitionType: licoos\n"))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	err := initDevcontainerCmd.RunE(cmd, []string{})
	require.NoError(t, err)

	out, err := os.ReadFile("devspace.yaml")
	require.NoError(t, err)
	require.Contains(t, string(out), "--config cfg --version 2.0.0")
	require.Contains(t, string(out), "./:${WORKSPACE}")
	require.Contains(t, string(out), "port: 3490")
}

func TestInitDevcontainerRunEGetwdError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	oldWd, err := os.Getwd()
	require.NoError(t, err)
	baseDir := t.TempDir()
	workDir := filepath.Join(baseDir, "work")
	require.NoError(t, os.MkdirAll(workDir, 0o755))
	require.NoError(t, os.Chdir(workDir))
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
	})
	resetVecuFlagChanged(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"configName": "cfg",
			"versions":   []map[string]any{{"version": "1.2.0"}},
		}}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("partitions:\n  - partitionName: linux\n    partitionType: licoos\n"))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	require.NoError(t, os.RemoveAll(workDir))
	err = initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"cfg"})
	require.Error(t, err)
}

func TestInitDevcontainerRunETemplateParseError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	resetVecuFlagChanged(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalTemplate := templateDataDevcontainer
	t.Cleanup(func() {
		templateDataDevcontainer = originalTemplate
	})
	templateDataDevcontainer = "{{"

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"configName": "cfg",
			"versions":   []map[string]any{{"version": "1.2.0"}},
		}}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("partitions:\n  - partitionName: linux\n    partitionType: licoos\n"))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	err := initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"cfg"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "template")
}

func TestInitDevcontainerRunECreateFileError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	workDir := chdirForTest(t)
	resetVecuFlagChanged(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"configName": "cfg",
			"versions":   []map[string]any{{"version": "1.2.0"}},
		}}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("partitions:\n  - partitionName: linux\n    partitionType: licoos\n"))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	require.NoError(t, os.Chmod(workDir, 0o555))
	t.Cleanup(func() {
		_ = os.Chmod(workDir, 0o755)
	})

	err := initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"cfg"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "error creating file")
}

func TestInitDevcontainerRunETemplateExecuteError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = chdirForTest(t)
	resetVecuFlagChanged(t)
	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")

	originalTemplate := templateDataDevcontainer
	t.Cleanup(func() {
		templateDataDevcontainer = originalTemplate
	})
	templateDataDevcontainer = "{{index .ContainingFolderName 999}}"

	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu-config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{{
			"configName": "cfg",
			"versions":   []map[string]any{{"version": "1.2.0"}},
		}}))
	})
	mux.HandleFunc("/project/api/v1/vecu-config/cfg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("partitions:\n  - partitionName: linux\n    partitionType: licoos\n"))
		require.NoError(t, err)
	})
	startVecuAPI8443Server(t, mux)

	err := initDevcontainerCmd.RunE(initDevcontainerCmd, []string{"cfg"})
	require.Error(t, err)
	require.Contains(t, strings.ToLower(err.Error()), "error executing template")
}

func TestIsAndroidStudioPartitionPresentInVecuConfigData(t *testing.T) {
	dataWithAndroidStudio := []byte("partitions:\n  - partitionName: androidstudio\n    partitionType: android\n")
	present, err := isAndroidStudioPartitionPresentInVecuConfigData(dataWithAndroidStudio)
	require.NoError(t, err)
	require.True(t, present)

	dataWithoutAndroidStudio := []byte("partitions:\n  - partitionName: linux\n    partitionType: licoos\n")
	present, err = isAndroidStudioPartitionPresentInVecuConfigData(dataWithoutAndroidStudio)
	require.NoError(t, err)
	require.False(t, present)

	_, err = isAndroidStudioPartitionPresentInVecuConfigData([]byte("partitions: ["))
	require.Error(t, err)
}
