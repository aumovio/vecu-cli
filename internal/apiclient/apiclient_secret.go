/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"

	"github.com/aumovio/vecu-cli/internal/api"
)

func (c *ApiClient) GetSecretList(ctx context.Context) (*api.ListSecretResponse, error) {
	resp, err := c.Api.GetV1SecretWithResponse(ctx)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

func (c *ApiClient) CreateSecret(ctx context.Context, req api.CreateUpdateSecretRequest) (*api.CreateSecretResponse, error) {
	resp, err := c.Api.PostV1SecretWithResponse(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

func (c *ApiClient) UpdateSecret(ctx context.Context, req api.CreateUpdateSecretRequest) (*api.UpdateSecretResponse, error) {
	resp, err := c.Api.PutV1SecretWithResponse(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

func (c *ApiClient) DeleteSecret(ctx context.Context, secretName api.SecretName) error {
	resp, err := c.Api.DeleteV1SecretWithResponse(ctx, api.DeleteSecretRequest{SecretName: secretName})
	if err != nil {
		return err
	}

	return resp.Result()
}

func (c *ApiClient) GetSecretNames(ctx context.Context) ([]string, error) {
	secretList, err := c.GetSecretList(ctx)
	if err != nil {
		return nil, err
	}

	secretNames := make([]string, 0, len(*secretList))
	for _, secret := range *secretList {
		secretNames = append(secretNames, secret.SecretName)
	}

	return secretNames, nil
}
