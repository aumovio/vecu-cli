/*
Copyright 2025 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"testing"

	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/stretchr/testify/require"
)

func TestAuthLoginCommandNoBrowserFlag(t *testing.T) {
	noBrowserFlag := authloginCmd.Flags().Lookup("no-browser")
	require.NotNil(t, noBrowserFlag)
	require.Equal(t, "false", noBrowserFlag.DefValue)
}

func TestAuthLoginRunEFetchServiceInfoError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	serverURL := "http://127.0.0.1:19999/project/api"
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject(serverURL)}))

	err := authloginCmd.RunE(authloginCmd, []string{})
	require.Error(t, err)
}
