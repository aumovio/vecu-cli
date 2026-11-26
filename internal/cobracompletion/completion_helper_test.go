/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cobracompletion

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestConfig creates a temporary config file for testing
func setupTestConfig(t *testing.T, cfg *config.Config) {
	t.Helper()

	// Create a temporary directory for test config
	tmpDir, err := os.MkdirTemp("", "vecu-test-*")
	require.NoError(t, err)

	// Override the home directory for testing
	originalHome := os.Getenv("HOME")
	vecuDir := filepath.Join(tmpDir, ".vecu")
	err = os.MkdirAll(vecuDir, 0755)
	require.NoError(t, err)

	os.Setenv("HOME", tmpDir)

	// Write the config file
	configPath := filepath.Join(vecuDir, "config.json")
	file, err := os.Create(configPath)
	require.NoError(t, err)
	defer file.Close()

	err = json.NewEncoder(file).Encode(cfg)
	require.NoError(t, err)

	// Cleanup function
	t.Cleanup(func() {
		os.Setenv("HOME", originalHome)
		os.RemoveAll(tmpDir)
	})
}

func TestGetProjectServerUrlsCompletionList(t *testing.T) {
	tests := []struct {
		name              string
		config            *config.Config
		toComplete        string
		expectedResults   []string
		expectedDirective cobra.ShellCompDirective
	}{
		{
			name: "returns all projects when no prefix given",
			config: &config.Config{
				Projects: []config.VecuProject{
					{ServerUrl: "https://dev.vecu.example.cloud/dev/api"},
					{ServerUrl: "https://qa.vecu.example.cloud/qa/api"},
					{ServerUrl: "https://prod.vecu.example.cloud/demo/api"},
				},
				CurrentProject: config.VecuProject{
					ServerUrl: "https://dev.vecu.example.cloud/dev/api",
				},
			},
			toComplete: "",
			expectedResults: []string{
				"https://dev.vecu.example.cloud/dev/api",
				"https://qa.vecu.example.cloud/qa/api",
				"https://prod.vecu.example.cloud/demo/api",
			},
			expectedDirective: cobra.ShellCompDirectiveDefault,
		},
		{
			name: "filters projects by dev prefix",
			config: &config.Config{
				Projects: []config.VecuProject{
					{ServerUrl: "https://dev.vecu.example.cloud/dev/api"},
					{ServerUrl: "https://qa.vecu.example.cloud/qa/api"},
					{ServerUrl: "https://prod.vecu.example.cloud/demo/api"},
				},
				CurrentProject: config.VecuProject{
					ServerUrl: "https://dev.vecu.example.cloud/dev/api",
				},
			},
			toComplete: "https://dev",
			expectedResults: []string{
				"https://dev.vecu.example.cloud/dev/api",
			},
			expectedDirective: cobra.ShellCompDirectiveDefault,
		},
		{
			name: "filters projects by qa prefix",
			config: &config.Config{
				Projects: []config.VecuProject{
					{ServerUrl: "https://dev.vecu.example.cloud/dev/api"},
					{ServerUrl: "https://qa.vecu.example.cloud/qa/api"},
					{ServerUrl: "https://qa.trial.vecu.example.cloud/qa/api"},
				},
				CurrentProject: config.VecuProject{
					ServerUrl: "https://dev.vecu.example.cloud/dev/api",
				},
			},
			toComplete: "https://qa",
			expectedResults: []string{
				"https://qa.vecu.example.cloud/qa/api",
				"https://qa.trial.vecu.example.cloud/qa/api",
			},
			expectedDirective: cobra.ShellCompDirectiveDefault,
		},
		{
			name: "returns empty when no matches found",
			config: &config.Config{
				Projects: []config.VecuProject{
					{ServerUrl: "https://dev.vecu.example.cloud/dev/api"},
					{ServerUrl: "https://qa.vecu.example.cloud/qa/api"},
				},
				CurrentProject: config.VecuProject{
					ServerUrl: "https://dev.vecu.example.cloud/dev/api",
				},
			},
			toComplete:        "https://staging",
			expectedResults:   []string{},
			expectedDirective: cobra.ShellCompDirectiveDefault,
		},
		{
			name: "handles empty projects list",
			config: &config.Config{
				Projects:       []config.VecuProject{},
				CurrentProject: config.VecuProject{ServerUrl: ""},
			},
			toComplete:        "",
			expectedResults:   []string{},
			expectedDirective: cobra.ShellCompDirectiveDefault,
		},
		{
			name: "handles single project",
			config: &config.Config{
				Projects: []config.VecuProject{
					{ServerUrl: "https://dev.vecu.example.cloud/dev/api"},
				},
				CurrentProject: config.VecuProject{
					ServerUrl: "https://dev.vecu.example.cloud/dev/api",
				},
			},
			toComplete: "",
			expectedResults: []string{
				"https://dev.vecu.example.cloud/dev/api",
			},
			expectedDirective: cobra.ShellCompDirectiveDefault,
		},
		{
			name: "filters with partial URL match",
			config: &config.Config{
				Projects: []config.VecuProject{
					{ServerUrl: "https://dev.eks-gateway.example.cloud/dev/api"},
					{ServerUrl: "https://dev.vecu.example.cloud/dev/api"},
				},
				CurrentProject: config.VecuProject{
					ServerUrl: "https://dev.vecu.example.cloud/dev/api",
				},
			},
			toComplete: "https://dev.vecu",
			expectedResults: []string{
				"https://dev.vecu.example.cloud/dev/api",
			},
			expectedDirective: cobra.ShellCompDirectiveDefault,
		},
		{
			name: "prefix matching is case sensitive",
			config: &config.Config{
				Projects: []config.VecuProject{
					{ServerUrl: "https://Dev.vecu.example.cloud/dev/api"},
					{ServerUrl: "https://dev.vecu.example.cloud/dev/api"},
				},
				CurrentProject: config.VecuProject{
					ServerUrl: "https://dev.vecu.example.cloud/dev/api",
				},
			},
			toComplete: "https://dev",
			expectedResults: []string{
				"https://dev.vecu.example.cloud/dev/api",
			},
			expectedDirective: cobra.ShellCompDirectiveDefault,
		},
		{
			name: "matches multiple projects with common prefix",
			config: &config.Config{
				Projects: []config.VecuProject{
					{ServerUrl: "https://dev.vecu.example.cloud/dev/api"},
					{ServerUrl: "https://dev.eks-gateway.example.cloud/dev/api"},
					{ServerUrl: "https://qa.vecu.example.cloud/qa/api"},
				},
				CurrentProject: config.VecuProject{
					ServerUrl: "https://dev.vecu.example.cloud/dev/api",
				},
			},
			toComplete: "https://dev",
			expectedResults: []string{
				"https://dev.vecu.example.cloud/dev/api",
				"https://dev.eks-gateway.example.cloud/dev/api",
			},
			expectedDirective: cobra.ShellCompDirectiveDefault,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup test config
			setupTestConfig(t, tt.config)

			// Execute
			results, directive := GetProjectServerUrlsCompletionList(tt.toComplete)

			// Assert
			assert.Equal(t, tt.expectedDirective, directive, "unexpected shell completion directive")
			assert.ElementsMatch(t, tt.expectedResults, results, "unexpected completion results")
		})
	}
}

func TestCompletionFunctionsApiClientError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, config.SaveConfig(&config.Config{
		CurrentProject: config.NewVecuProject("http://127.0.0.1:1/project/api"),
	}))

	cases := []struct {
		name string
		fn   func() ([]string, cobra.ShellCompDirective)
	}{
		{name: "GetVecuCompletionList", fn: func() ([]string, cobra.ShellCompDirective) {
			return GetVecuCompletionList("")
		}},
		{name: "GetVecuConfigurationNamesCompletionList", fn: func() ([]string, cobra.ShellCompDirective) {
			return GetVecuConfigurationNamesCompletionList("")
		}},
		{name: "GetVecuConfigurationVersionsCompletionList", fn: func() ([]string, cobra.ShellCompDirective) {
			return GetVecuConfigurationVersionsCompletionList("cfg", "")
		}},
		{name: "GetPartitionCompletionList", fn: func() ([]string, cobra.ShellCompDirective) {
			return GetPartitionCompletionList("vecu", "")
		}},
		{name: "GetPartitionsForVecuConfigCompletionList", fn: func() ([]string, cobra.ShellCompDirective) {
			return GetPartitionsForVecuConfigCompletionList("cfg", "1.0.0", "")
		}},
		{name: "GetVmCompletionList", fn: func() ([]string, cobra.ShellCompDirective) {
			return GetVmCompletionList("")
		}},
		{name: "GetVmConfigurationNamesCompletionList", fn: func() ([]string, cobra.ShellCompDirective) {
			return GetVmConfigurationNamesCompletionList("")
		}},
		{name: "GetVmConfigurationVersionsCompletionList", fn: func() ([]string, cobra.ShellCompDirective) {
			return GetVmConfigurationVersionsCompletionList("cfg", "")
		}},
		{name: "GetSecretNamesCompletionList", fn: func() ([]string, cobra.ShellCompDirective) {
			return GetSecretNamesCompletionList("")
		}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			results, directive := c.fn()
			require.Nil(t, results)
			require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
		})
	}
}

func TestGetProjectServerUrlsCompletionList_NoConfigFile(t *testing.T) {
	// Create a temporary directory without config file
	tmpDir, err := os.MkdirTemp("", "vecu-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	// Execute
	results, directive := GetProjectServerUrlsCompletionList("")

	// Assert - should return NoFileComp directive when config doesn't exist
	assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	assert.Nil(t, results)
}

func TestFilterMatching(t *testing.T) {
	tests := []struct {
		name     string
		options  []string
		prefix   string
		expected []string
	}{
		{
			name:     "matches with common prefix",
			options:  []string{"apple", "application", "apply", "banana"},
			prefix:   "app",
			expected: []string{"apple", "application", "apply"},
		},
		{
			name:     "no matches",
			options:  []string{"apple", "banana", "cherry"},
			prefix:   "grape",
			expected: []string{},
		},
		{
			name:     "empty prefix matches all",
			options:  []string{"apple", "banana", "cherry"},
			prefix:   "",
			expected: []string{"apple", "banana", "cherry"},
		},
		{
			name:     "exact match",
			options:  []string{"apple", "banana", "cherry"},
			prefix:   "apple",
			expected: []string{"apple"},
		},
		{
			name:     "empty options",
			options:  []string{},
			prefix:   "test",
			expected: []string{},
		},
		{
			name:     "case sensitive matching",
			options:  []string{"Apple", "apple", "APPLE"},
			prefix:   "app",
			expected: []string{"apple"},
		},
		{
			name:     "partial URL matching",
			options:  []string{"https://dev.example.com", "https://qa.example.com", "https://prod.example.com"},
			prefix:   "https://dev",
			expected: []string{"https://dev.example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterMatching(tt.options, tt.prefix)
			assert.ElementsMatch(t, tt.expected, result)
		})
	}
}
