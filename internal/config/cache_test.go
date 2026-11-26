/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/tools/clientcmd/api"

	"github.com/aumovio/vecu-cli/internal/filesystem"
)

func TestCacheSave(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T)
		obj     any
		wantErr string
	}{
		{
			name: "save valid object",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			obj: NewVecuProject(testServerUrl),
		},
		{
			name: "save nil object",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			obj: nil,
		},
		{
			name: "EnsureDirs fails on read-only home",
			setup: func(t *testing.T) {
				tmpHome := setupTempHome(t)
				require.NoError(t, os.Chmod(tmpHome, 0555))
				t.Cleanup(func() { _ = os.Chmod(tmpHome, 0755) })
			},
			obj:     NewVecuProject(testServerUrl),
			wantErr: "permission denied",
		},
		{
			name: "os.Create fails on read-only cache dir",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				require.NoError(t, os.Chmod(filesystem.CacheDir(), 0555))
				t.Cleanup(func() { _ = os.Chmod(filesystem.CacheDir(), 0755) })
			},
			obj:     NewVecuProject(testServerUrl),
			wantErr: "permission denied",
		},
		{
			name: "unserialisable object fails",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			obj:     make(chan int),
			wantErr: "unsupported type",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			err := CacheSave(testCacheFile, c.obj)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				require.NoError(t, err)
				if c.obj != nil {
					var got VecuProject
					require.NoError(t, CacheLoad(testCacheFile, &got))
					assert.Equal(t, c.obj, got)
				}
			}
		})
	}
}

func TestCacheLoad(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T)
		wantErr string
		wantVal *VecuProject
	}{
		{
			name: "load existing valid file",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, CacheSave(testCacheFile, NewVecuProject(testServerUrl)))
			},
			wantVal: &VecuProject{ServerUrl: testServerUrl},
		},
		{
			name: "load missing file returns ErrCacheMiss",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			wantErr: ErrCacheMiss.Error(),
		},
		{
			name: "load corrupted file returns error",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				path := filepath.Join(filesystem.CacheDir(), testCacheFile)
				require.NoError(t, os.WriteFile(path, []byte("not json"), 0644))
			},
			wantErr: "invalid character",
		},
		{
			name: "open fails with permission denied",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, CacheSave(testCacheFile, NewVecuProject(testServerUrl)))
				path := filepath.Join(filesystem.CacheDir(), testCacheFile)
				require.NoError(t, os.Chmod(path, 0000))
				t.Cleanup(func() { _ = os.Chmod(path, 0644) })
			},
			wantErr: "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			var got VecuProject
			err := CacheLoad(testCacheFile, &got)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, *c.wantVal, got)
			}
		})
	}
}

func TestCacheDelete(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T)
		wantErr string
	}{
		{
			name: "delete existing file",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, CacheSave(testCacheFile, NewVecuProject(testServerUrl)))
			},
		},
		{
			name: "delete non-existent file succeeds",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
			},
		},
		{
			name: "stat fails on unreadable parent",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				require.NoError(t, os.Chmod(filesystem.CacheDir(), 0000))
				t.Cleanup(func() { _ = os.Chmod(filesystem.CacheDir(), 0755) })
			},
			wantErr: "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			err := CacheDelete(testCacheFile)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCacheSaveKubeconfig(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T)
		config  api.Config
		wantErr string
	}{
		{
			name: "save valid kubeconfig",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
			},
			config: testKubeconfig(),
		},
		{
			name: "save to read-only cache dir fails",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				require.NoError(t, os.Chmod(filesystem.CacheDir(), 0555))
				t.Cleanup(func() { _ = os.Chmod(filesystem.CacheDir(), 0755) })
			},
			config:  api.Config{},
			wantErr: "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			err := CacheSaveKubeconfig(testKubeconfigFile, c.config)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				require.NoError(t, err)
				loaded, err := CacheLoadKubeconfig(testKubeconfigFile)
				require.NoError(t, err)
				assert.NotNil(t, loaded)
			}
		})
	}
}

func TestCacheLoadKubeconfig(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T)
		wantErr string
	}{
		{
			name: "load valid kubeconfig",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				require.NoError(t, CacheSaveKubeconfig(testKubeconfigFile, testKubeconfig()))
			},
		},
		{
			name: "load missing file returns error",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			wantErr: "no such file",
		},
		{
			name: "load corrupted kubeconfig returns error",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				path := filepath.Join(filesystem.CacheDir(), testKubeconfigFile)
				require.NoError(t, os.WriteFile(path, []byte("not yaml {{{"), 0644))
			},
			wantErr: "json parse error",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			cfg, err := CacheLoadKubeconfig(testKubeconfigFile)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, cfg)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, cfg)
			}
		})
	}
}
