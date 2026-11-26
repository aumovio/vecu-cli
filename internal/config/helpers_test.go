/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package config

import (
	"testing"

	"k8s.io/client-go/tools/clientcmd/api"
)

const (
	testServerUrl        = "https://example.com/dev/api"
	testStagingServerUrl = "https://example.com/staging/api"
)

const (
	testCacheFile      = "test_file"
	testKubeconfigFile = "test_kubeconfig"
)

func setupTempHome(t *testing.T) string {
	t.Helper()
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	return tmpHome
}

func testKubeconfig() api.Config {
	return api.Config{
		Clusters:  map[string]*api.Cluster{"test": {Server: "https://localhost"}},
		AuthInfos: map[string]*api.AuthInfo{"test": {Token: "tok"}},
		Contexts:  map[string]*api.Context{"test": {Cluster: "test", AuthInfo: "test"}},
	}
}
