/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestRootCommandMetadata(t *testing.T) {
	require.Equal(t, "vecu", rootCmd.Use)
	require.Equal(t, "vECU Command Line Interface", rootCmd.Short)
	require.Contains(t, rootCmd.Long, "manage vECUs")
}

func TestRootCommandFlags(t *testing.T) {
	verboseFlagDef := rootCmd.PersistentFlags().Lookup("verbose")
	require.NotNil(t, verboseFlagDef)
	require.Equal(t, "v", verboseFlagDef.Shorthand)
	require.Equal(t, "false", verboseFlagDef.DefValue)

	toggleFlag := rootCmd.Flags().Lookup("toggle")
	require.NotNil(t, toggleFlag)
	require.Equal(t, "t", toggleFlag.Shorthand)
}

func TestExecuteNoErrorPath(t *testing.T) {
	rootCmd.SetArgs([]string{})
	require.NotPanics(t, func() {
		Execute()
	})
}

func TestExecuteErrorPathExitsWithStatus1(t *testing.T) {
	if os.Getenv("VECU_ROOT_EXECUTE_HELPER") == "1" {
		rootCmd = &cobra.Command{
			Use: "vecu",
			RunE: func(cmd *cobra.Command, args []string) error {
				return errors.New("boom")
			},
		}
		Execute()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestExecuteErrorPathExitsWithStatus1")
	cmd.Env = append(os.Environ(), "VECU_ROOT_EXECUTE_HELPER=1")
	err := cmd.Run()
	require.Error(t, err)

	exitErr, ok := err.(*exec.ExitError)
	require.True(t, ok)
	require.Equal(t, 1, exitErr.ExitCode())
}
