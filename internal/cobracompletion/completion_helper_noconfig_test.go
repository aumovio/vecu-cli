/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cobracompletion

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

// All completion functions that depend on getApiClient() should return nil + NoFileComp
// when no project is configured.

func TestCompletionFunctionsNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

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
			assert.Nil(t, results)
			assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
		})
	}
}
