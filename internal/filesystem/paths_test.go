/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package filesystem

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBaseDir(t *testing.T) {
	tmpHome := setupTempHome(t)

	got := BaseDir()
	assert.Equal(t, filepath.Join(tmpHome, ".vecu"), got)
}

func TestCacheDir(t *testing.T) {
	tmpHome := setupTempHome(t)

	got := CacheDir()
	assert.Equal(t, filepath.Join(tmpHome, ".vecu", "cache"), got)
}

func TestCertsDir(t *testing.T) {
	tmpHome := setupTempHome(t)

	got := CertsDir()
	assert.Equal(t, filepath.Join(tmpHome, ".vecu", "certs"), got)
}

func TestConfigFilePath(t *testing.T) {
	tmpHome := setupTempHome(t)

	got := ConfigFilePath()
	assert.Equal(t, filepath.Join(tmpHome, ".vecu", "config.json"), got)
}

func TestKubeConfigFilePath(t *testing.T) {
	tmpHome := setupTempHome(t)

	got := KubeConfigFilePath()
	assert.Equal(t, filepath.Join(tmpHome, ".vecu", "cache", "kubeconfig.yaml"), got)
}

func TestEnsureDirs(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T) string
		wantErr string
	}{
		{
			name: "creates all directories",
			setup: func(t *testing.T) string {
				return setupTempHome(t)
			},
		},
		{
			name: "succeeds when dirs already exist",
			setup: func(t *testing.T) string {
				tmpHome := setupTempHome(t)
				require.NoError(t, EnsureDirs())
				return tmpHome
			},
		},
		{
			name: "fails on read-only home",
			setup: func(t *testing.T) string {
				tmpHome := setupTempHome(t)
				require.NoError(t, os.Chmod(tmpHome, 0555))
				t.Cleanup(func() { _ = os.Chmod(tmpHome, 0755) })
				return tmpHome
			},
			wantErr: "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tmpHome := c.setup(t)
			err := EnsureDirs()
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.DirExists(t, filepath.Join(tmpHome, ".vecu"))
				assert.DirExists(t, filepath.Join(tmpHome, ".vecu", "cache"))
				assert.DirExists(t, filepath.Join(tmpHome, ".vecu", "certs"))
			}
		})
	}
}
