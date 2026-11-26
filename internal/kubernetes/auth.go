/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package kubernetes

import (
	"time"

	"github.com/aumovio/vecu-cli/internal/config"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/pkg/apis/clientauthentication/v1beta1"
)

func generateKubernetesToken() (v1beta1.ExecCredential, error) {
	var credential v1beta1.ExecCredential

	credential.Kind = "ExecCredential"
	credential.APIVersion = "client.authentication.k8s.io/v1beta1"
	credential.Status = new(v1beta1.ExecCredentialStatus)

	tokenResponse, err := getKubeConfigData()
	if err != nil {
		return credential, err
	}

	expirationTime := v1.NewTime(tokenResponse.Expiration)
	credential.Status.ExpirationTimestamp = &expirationTime
	credential.Status.Token = tokenResponse.AccessToken

	return credential, nil
}

func GetKubernetesToken() (v1beta1.ExecCredential, error) {
	var credential v1beta1.ExecCredential
	const buffer = 4 * time.Hour

	err := config.CacheLoad("exec_credential", &credential)
	if err == nil {
		if credential.Status.ExpirationTimestamp != nil && !credential.Status.ExpirationTimestamp.IsZero() {
			if credential.Status.ExpirationTimestamp.Time.Add(-buffer).After(time.Now().UTC()) {
				return credential, nil
			}
		}
	}
	if err != nil && err != config.ErrCacheMiss {
		return credential, err
	}

	credential, err = generateKubernetesToken()
	if err != nil {
		return credential, err
	}

	err = config.CacheSave("exec_credential", credential)
	return credential, err
}

func InvalidateKubernetesToken() error {
	return config.CacheDelete("exec_credential")
}
