/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"

	"github.com/aumovio/vecu-cli/internal/api"
)

// SetQuotaVecuConfiguration sets quota for a vECU configuration by name.
// It returns a pointer to PutQuotaResponse (the updated quota information) or an error if the request fails.
func (c *ApiClient) SetQuotaVecuConfiguration(ctx context.Context, configName api.ConfigName, body api.PutV1QuotaConfigNameJSONRequestBody) (*api.PutQuotaResponse, error) {
	resp, err := c.Api.PutV1QuotaConfigNameWithResponse(ctx, configName, body)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// GetQuotaVecuConfiguration gets quota for a vECU configuration by name.
// It returns a pointer to GetQuotaResponse (the current quota information) or an error if the request fails.
func (c *ApiClient) GetQuotaVecuConfiguration(ctx context.Context, configName api.ConfigName) (*api.GetQuotaResponse, error) {
	resp, err := c.Api.GetV1QuotaConfigNameWithResponse(ctx, configName)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// GetQuota gets quota for all vECU configurations.
// It returns a pointer to ListGetQuotasResponse or an error if the request fails.
func (c *ApiClient) GetQuota(ctx context.Context) (*api.ListGetQuotasResponse, error) {
	resp, err := c.Api.GetV1QuotaWithResponse(ctx)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}
