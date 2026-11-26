/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/aumovio/vecu-cli/internal/filesystem"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

var ErrCacheMiss = errors.New("key not found in cache")

func CacheSave(name string, obj any) error {
	if err := filesystem.EnsureDirs(); err != nil {
		return err
	}
	path := filepath.Join(filesystem.CacheDir(), name)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := json.NewEncoder(file).Encode(obj); err != nil {
		return err
	}
	return nil
}

func CacheLoad(name string, v any) error {
	path := filepath.Join(filesystem.CacheDir(), name)
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return ErrCacheMiss
	} else if err != nil {
		return err
	}
	defer file.Close()

	return json.NewDecoder(file).Decode(v)
}

func CacheDelete(name string) error {
	path := filepath.Join(filesystem.CacheDir(), name)

	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		// File not present, nothing to delete
		return nil
	}
	if err != nil {
		return err
	}

	return os.Remove(path)
}

func CacheSaveKubeconfig(name string, config api.Config) error {
	path := filepath.Join(filesystem.CacheDir(), name)

	return clientcmd.WriteToFile(config, path)
}

func CacheLoadKubeconfig(name string) (*api.Config, error) {
	path := filepath.Join(filesystem.CacheDir(), name)
	fileContent, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return clientcmd.Load(fileContent)
}
