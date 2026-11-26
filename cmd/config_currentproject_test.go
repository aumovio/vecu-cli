/*
Copyright 2025 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"testing"

	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/stretchr/testify/require"
)

func TestConfigCurrentProjectRunESuccess(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg := &config.Config{
		Projects:       []config.VecuProject{config.NewVecuProject("http://127.0.0.1/project/api")},
		CurrentProject: config.NewVecuProject("http://127.0.0.1/project/api"),
	}
	require.NoError(t, config.SaveConfig(cfg))

	output := captureStdout(t, func() {
		err := configCurrentProjectCmd.RunE(configCurrentProjectCmd, []string{})
		require.NoError(t, err)
	})
	require.Contains(t, output, "http://127.0.0.1/project/api")
}
