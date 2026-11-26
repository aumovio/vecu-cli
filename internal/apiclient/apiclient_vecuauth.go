/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"

	"github.com/aumovio/vecu-cli/internal/api"
)

// GetKubeClientConfig retrieves the kube client configuration for direct access to the vECU.
// It returns a pointer to the AccessTokenResponse or an error if the request fails.
func (c *ApiClient) GetKubeClientConfig(ctx context.Context) (*api.AccessTokenResponse, error) {
	resp, err := c.Api.GetV1VecuAccessTokenWithResponse(ctx)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}
