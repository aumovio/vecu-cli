/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/aumovio/vecu-cli/internal/filesystem"
)

// FUNC_REQ: req_vt_ix0j5l

var ErrNotConfigured = errors.New(`vecu tools is not configured yet. 
Please use "vecu config set-project" to configure the project.

Example: vecu config set-project https://<environment>.<host>/<project>/api`)
var ErrProjectNotFound = errors.New("project not found in config file")
var ErrVecuExists = errors.New("vecu already exists in config file")
var ErrVecuNotFound = errors.New("vecu not found in config file")
var ErrNoVecuProjectSelected = errors.New("no vecu project selected")

type VecuProject struct {
	ServerUrl string `json:"serverUrl"` // access to backend api
}

func NewVecuProject(serverUrl string) VecuProject {
	return VecuProject{
		ServerUrl: serverUrl,
	}
}

type Vecu struct {
	DisplayName string `json:"displayName"`
	VecuId      string `json:"vecuId"`
}

type Config struct {
	Projects       []VecuProject `json:"projects"`
	CurrentProject VecuProject   `json:"currentProject"`
}

func (c *Config) AddProject(project VecuProject) error {
	if c.Projects != nil {
		projectExists := false
		for _, p := range c.Projects {
			if p.ServerUrl == project.ServerUrl {
				fmt.Println("Project already exists in config file.")
				projectExists = true
				break
			}
		}
		if !projectExists {
			fmt.Printf("Adding project %s to config file.\n", project.ServerUrl)
			c.Projects = append(c.Projects, project)
		}
	} else {
		fmt.Printf("Adding project %s to config file.\n", project.ServerUrl)
		c.Projects = []VecuProject{project}
	}
	c.SetCurrentProject(project)
	return nil
}

func (c *Config) SetCurrentProject(project VecuProject) {
	c.CurrentProject = VecuProject{
		ServerUrl: project.ServerUrl,
	}
}

func (c *Config) GetCurrentProject() VecuProject {
	return c.CurrentProject
}

func (c *Config) PrintCurrentProject() error {
	currentProject, err := json.MarshalIndent(c.GetCurrentProject(), "", "  ")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(string(currentProject))
	return nil
}

func (c *Config) PrintConfig() error {
	cfgJson, err := json.MarshalIndent(c, "", "  ")

	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(string(cfgJson))
	return nil
}

func CreateEmptyConfig() (*Config, error) {
	return &Config{}, nil
}

func LoadConfig() (*Config, error) {
	path := filesystem.ConfigFilePath()
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, ErrNotConfigured
	} else if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg Config
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func SaveConfig(cfg *Config) error {
	if err := filesystem.EnsureDirs(); err != nil {
		return err
	}
	path := filesystem.ConfigFilePath()
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := json.NewEncoder(file).Encode(cfg); err != nil {
		return err
	}
	return nil
}

func GetCurrentProjectServerUrl() (string, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return "", err
	}
	if cfg.CurrentProject.ServerUrl == "" {
		return "", ErrNoVecuProjectSelected
	}
	return cfg.CurrentProject.ServerUrl, nil
}
