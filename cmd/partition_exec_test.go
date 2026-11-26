/*
Copyright 2025 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestPartitionExecRunEUsageError(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return staticErr("usage failed") })
	err := partitionExecCmd.RunE(cmd, []string{})
	require.EqualError(t, err, "usage failed")
}

func TestPartitionExecValidArgsFunctionBranches(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	completions, directive := partitionExecCmd.ValidArgsFunction(partitionExecCmd, []string{}, "vec")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	completions, directive = partitionExecCmd.ValidArgsFunction(partitionExecCmd, []string{"vecu-1"}, "par")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}
