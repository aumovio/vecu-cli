/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aumovio/vecu-cli/internal/filesystem"
)

func TestNewVecuProject(t *testing.T) {
	p := NewVecuProject(testServerUrl)
	assert.Equal(t, testServerUrl, p.ServerUrl)
}

func TestCreateEmptyConfig(t *testing.T) {
	cfg, err := CreateEmptyConfig()
	assert.NoError(t, err)
	assert.NotNil(t, cfg)
	assert.Nil(t, cfg.Projects)
	assert.Empty(t, cfg.CurrentProject.ServerUrl)
}

func TestConfig_AddProject(t *testing.T) {
	cases := []struct {
		name        string
		initial     *Config
		project     VecuProject
		wantCount   int
		wantCurrent string
	}{
		{
			name:        "add to nil projects list",
			initial:     &Config{},
			project:     NewVecuProject(testServerUrl),
			wantCount:   1,
			wantCurrent: testServerUrl,
		},
		{
			name: "add new project to existing list",
			initial: &Config{
				Projects: []VecuProject{NewVecuProject(testServerUrl)},
			},
			project:     NewVecuProject(testStagingServerUrl),
			wantCount:   2,
			wantCurrent: testStagingServerUrl,
		},
		{
			name: "add duplicate project does not duplicate",
			initial: &Config{
				Projects: []VecuProject{NewVecuProject(testServerUrl)},
			},
			project:     NewVecuProject(testServerUrl),
			wantCount:   1,
			wantCurrent: testServerUrl,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.initial.AddProject(c.project)
			assert.NoError(t, err)
			assert.Len(t, c.initial.Projects, c.wantCount)
			assert.Equal(t, c.wantCurrent, c.initial.CurrentProject.ServerUrl)
		})
	}
}

func TestConfig_SetCurrentProject(t *testing.T) {
	cfg := &Config{}
	p := NewVecuProject(testServerUrl)
	cfg.SetCurrentProject(p)
	assert.Equal(t, testServerUrl, cfg.CurrentProject.ServerUrl)
}

func TestConfig_GetCurrentProject(t *testing.T) {
	cfg := &Config{CurrentProject: NewVecuProject(testServerUrl)}
	got := cfg.GetCurrentProject()
	assert.Equal(t, testServerUrl, got.ServerUrl)
}

func TestConfig_PrintCurrentProject(t *testing.T) {
	cfg := &Config{CurrentProject: NewVecuProject(testServerUrl)}
	err := cfg.PrintCurrentProject()
	assert.NoError(t, err)
}

func TestConfig_PrintConfig(t *testing.T) {
	cfg := &Config{
		Projects:       []VecuProject{NewVecuProject(testServerUrl)},
		CurrentProject: NewVecuProject(testServerUrl),
	}
	err := cfg.PrintConfig()
	assert.NoError(t, err)
}

func TestSaveConfig(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T)
		cfg     *Config
		wantErr string
	}{
		{
			name: "save valid config",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			cfg: &Config{
				Projects:       []VecuProject{NewVecuProject(testServerUrl)},
				CurrentProject: NewVecuProject(testServerUrl),
			},
		},
		{
			name: "EnsureDirs fails on read-only home",
			setup: func(t *testing.T) {
				tmpHome := setupTempHome(t)
				require.NoError(t, os.Chmod(tmpHome, 0555))
				t.Cleanup(func() { _ = os.Chmod(tmpHome, 0755) })
			},
			cfg:     &Config{},
			wantErr: "permission denied",
		},
		{
			name: "os.Create fails on read-only base dir",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				require.NoError(t, os.Chmod(filesystem.BaseDir(), 0555))
				t.Cleanup(func() { _ = os.Chmod(filesystem.BaseDir(), 0755) })
			},
			cfg:     &Config{},
			wantErr: "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			err := SaveConfig(c.cfg)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
			} else {
				require.NoError(t, err)
				loaded, err := LoadConfig()
				require.NoError(t, err)
				assert.Equal(t, c.cfg, loaded)
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T)
		wantErr string
		wantCfg bool
	}{
		{
			name: "load existing config",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, SaveConfig(&Config{
					Projects:       []VecuProject{NewVecuProject(testServerUrl)},
					CurrentProject: NewVecuProject(testServerUrl),
				}))
			},
			wantCfg: true,
		},
		{
			name: "missing config returns ErrNotConfigured",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			wantErr: ErrNotConfigured.Error(),
		},
		{
			name: "corrupted config returns error",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, filesystem.EnsureDirs())
				require.NoError(t, os.WriteFile(filesystem.ConfigFilePath(), []byte("not json"), 0644))
			},
			wantErr: "invalid character",
		},
		{
			name: "open fails with permission denied",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, SaveConfig(&Config{}))
				require.NoError(t, os.Chmod(filesystem.ConfigFilePath(), 0000))
				t.Cleanup(func() { _ = os.Chmod(filesystem.ConfigFilePath(), 0644) })
			},
			wantErr: "permission denied",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			cfg, err := LoadConfig()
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

func TestGetCurrentProjectServerUrl(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T)
		wantUrl string
		wantErr string
	}{
		{
			name: "returns current project URL",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, SaveConfig(&Config{
					CurrentProject: NewVecuProject(testServerUrl),
				}))
			},
			wantUrl: testServerUrl,
		},
		{
			name: "no config file returns error",
			setup: func(t *testing.T) {
				setupTempHome(t)
			},
			wantErr: ErrNotConfigured.Error(),
		},
		{
			name: "empty current project returns ErrNoVecuProjectSelected",
			setup: func(t *testing.T) {
				setupTempHome(t)
				require.NoError(t, SaveConfig(&Config{}))
			},
			wantErr: ErrNoVecuProjectSelected.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			url, err := GetCurrentProjectServerUrl()
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Empty(t, url)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantUrl, url)
			}
		})
	}
}
