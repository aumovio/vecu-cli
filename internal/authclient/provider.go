/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package authclient

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type ProviderConfig struct {
	url string
}

func NewOIDCProvider(keycloakUrl string) OIDCProvider {
	discoveryUrl := fmt.Sprintf("%s/.well-known/openid-configuration", strings.TrimRight(keycloakUrl, "/"))

	return OIDCProvider{
		config: ProviderConfig{
			url: discoveryUrl,
		},
	}
}

type OIDCProvider struct {
	config ProviderConfig
}

func (i *OIDCProvider) Discover() (*OIDCDiscoveryResponse, error) {

	res, err := http.DefaultClient.Get(i.config.url)

	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var response OIDCDiscoveryResponse

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

type OIDCDiscoveryResponse struct {
	DeviceAuthEndpoint string `json:"device_authorization_endpoint"`
	TokenEndpoint      string `json:"token_endpoint"`
}
