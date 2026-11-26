/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/aumovio/vecu-cli/internal/api"
)

// FetchServiceInfo retrieves authentication configuration from the server's serviceinfo endpoint.
//
// This is a standalone function rather than a method on ApiClient because it is used
// during the authentication bootstrap process - the ApiClient cannot be fully initialized
// until we have the authentication info (KeycloakUrl, CliClientId, Scope) that this
// function retrieves.
//
// The function extracts the project ID and API URL from the provided server URL,
// makes an authenticated request to the serviceinfo endpoint, and returns the
// authentication configuration needed to complete the OAuth flow.
func FetchServiceInfo(serverUrl, token string) (*api.ServiceInfoResponse, error) {
	projectId, apiUrl, err := extractProjectIdAndApiUrl(serverUrl)
	if err != nil {
		return nil, err
	}

	c, err := api.NewClientWithResponses(apiUrl, api.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authentication", fmt.Sprintf("Bearer %s", token))
		req.Header.Set("Project-Id", projectId)
		slog.Debug("HttpRequest", "url", req.URL, "headers", req.Header)
		return nil
	}))
	if err != nil {
		return nil, err
	}

	resp, err := c.GetV1ServiceinfoWithResponse(context.Background())
	if err != nil {
		return nil, fmt.Errorf("url is incorrect or server is down: %w", err)
	}
	if resp == nil || resp.HTTPResponse == nil {
		return nil, fmt.Errorf("no response from server")
	}
	if resp.HTTPResponse.StatusCode != http.StatusOK || resp.JSON200 == nil {
		return nil, fmt.Errorf("fetching serviceinfo failed: status=%d", resp.HTTPResponse.StatusCode)
	}
	if resp.JSON200.AuthType == nil {
		return nil, fmt.Errorf("auth_type is missing in authentication info")
	}
	if resp.JSON200.KeycloakUrl == nil {
		return nil, fmt.Errorf("keycloak_url is missing in authentication info")
	}
	if resp.JSON200.CliClientId == nil {
		return nil, fmt.Errorf("cli_client_id is missing in authentication info")
	}
	if resp.JSON200.Scope == nil {
		return nil, fmt.Errorf("scope is missing in authentication info")
	}

	return resp.Result()
}

// GetV1Versioninfo retrieves the version information of the Backend and vecu-creator.
// It returns a pointer to VersionInfoResponse containing the version details or an error if the request fails.
func (c *ApiClient) GetV1Versioninfo(ctx context.Context) (*api.VersionInfoResponse, error) {
	resp, err := c.Api.GetV1VersioninfoWithResponse(ctx)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}
