/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package filesystem

import (
	"os"
	"path/filepath"
)

func BaseDir() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		panic("Unable to get user home directory")
	}
	return filepath.Join(dir, ".vecu")
}

func CacheDir() string {
	return filepath.Join(BaseDir(), "cache")
}

func CertsDir() string {
	return filepath.Join(BaseDir(), "certs")
}

func ConfigFilePath() string {
	return filepath.Join(BaseDir(), "config.json")
}

func KubeConfigFilePath() string {
	return filepath.Join(CacheDir(), "kubeconfig.yaml")
}

func EnsureDirs() error {
	paths := []string{BaseDir(), CacheDir(), CertsDir()}
	for _, p := range paths {
		if err := os.MkdirAll(p, 0755); err != nil {
			return err
		}
	}
	return nil
}
