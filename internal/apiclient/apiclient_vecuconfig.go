/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"

	"github.com/aumovio/vecu-cli/internal/api"
)

// GetVecuConfig retrieves the vecuconfig of a vECU by its display name.
// It returns the vecuconfig as a string or an error if the vECU is not found.
func (c *ApiClient) GetVecuConfig(ctx context.Context, vecuName string) (string, error) {
	vecu, err := c.GetVecu(ctx, vecuName)
	if err != nil {
		return "", err
	}
	return *vecu.Configuration.ConfigName, nil
}

// GetVecuConfigurationList retrieves the list of vECU configurations.
// It returns a pointer to the ListConfigResponse or an error if the request fails.
func (c *ApiClient) GetVecuConfigurationList(ctx context.Context) (*api.ListVECUConfigResponse, error) {
	resp, err := c.Api.GetV1VecuConfigWithResponse(ctx)

	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// GetVecuConfigurationFileByConfigName retrieves the configuration file for a specific vECU configuration by its name and version.
// It returns the configuration file as a byte slice or an error if the request fails.
func (c *ApiClient) GetVecuConfigurationFileByConfigName(ctx context.Context, configName api.ConfigName, version api.Version) ([]byte, error) {

	params := api.GetV1VecuConfigConfigNameParams{
		Version: &version,
	}

	if version == "" {
		params.Version = nil
	}

	resp, err := c.Api.GetV1VecuConfigConfigNameWithResponse(ctx, configName, &params)

	if err != nil {
		return nil, err
	}

	slog.Debug("GetV1VecuConfigConfigNameWithResponse", "configName", configName, "version", version, "body", string(resp.Body))

	_, err = resp.Result()
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// PostVecuConfigurationFile uploads a new vECU configuration file.
// It takes the configuration name, content type, and the body of the file as parameters.
// It returns a pointer to the UploadConfigResponse or an error if the request fails.
func (c *ApiClient) PostVecuConfigurationFile(ctx context.Context, configName api.ConfigName, contentType string, body io.Reader) (*api.UploadConfigResponse, error) {
	params := api.PostV1VecuConfigParams{
		ConfigName: configName,
	}

	resp, err := c.Api.PostV1VecuConfigWithBodyWithResponse(ctx, &params, contentType, body)

	if err != nil {
		return nil, err
	}

	slog.Debug("PostV1VecuConfigWithBodyWithResponse", "configName", configName, "body", resp)

	return resp.Result()
}

// DeleteVecuConfigurationFile deletes a specific version of a vECU configuration file by its name and versions.
// It returns a pointer to the DeleteConfigResponse or an error if the request fails.
func (c *ApiClient) DeleteVecuConfigurationFile(ctx context.Context, configName api.ConfigName, versions []api.Version) (*api.DeleteConfigResponse, error) {

	body := api.DeleteV1VecuConfigConfigNameJSONRequestBody{
		VersionsToDelete: &versions,
	}

	resp, err := c.Api.DeleteV1VecuConfigConfigNameWithResponse(ctx, configName, body)

	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// GetVecuConfigurationNames retrieves the names of all vECU configurations.
// It returns a slice of strings containing the configuration names or an error if the request fails.
func (c *ApiClient) GetVecuConfigurationNames(ctx context.Context) ([]string, error) {
	vecuConfigList, err := c.GetVecuConfigurationList(ctx)

	if err != nil {
		return nil, err
	}

	var vecuConfigNames []string

	for _, config := range *vecuConfigList {
		vecuConfigNames = append(vecuConfigNames, *config.ConfigName)
	}
	return vecuConfigNames, nil
}

// GetVecuConfigurationVersions retrieves the versions of a specific vECU configuration by its name.
// It returns a slice of ConfigurationVersion or an error if the request fails or if the configuration is not found.
func (c *ApiClient) GetVecuConfigurationVersions(ctx context.Context, configName string) ([]api.ConfigurationVersion, error) {
	vecuConfigList, err := c.GetVecuConfigurationList(ctx)

	if err != nil {
		return nil, err
	}

	for _, config := range *vecuConfigList {
		if *config.ConfigName == configName {
			vecuConfigVersions := config.Versions
			slices.SortFunc(*vecuConfigVersions, func(a, b api.ConfigurationVersion) int {
				return cmp.Compare(a.Version, b.Version)
			})
			return *vecuConfigVersions, nil
		}
	}
	return nil, fmt.Errorf("configuration with name %v not found", configName)
}

// GetLatestVersionForVecuConfig retrieves the latest version of a specific vECU configuration by its name.
// It returns the latest version string (e.g., "1.2.3") or an error if the request fails or if the configuration is not found.
func (c *ApiClient) GetLatestVersionForVecuConfig(ctx context.Context, configName string) (api.Version, error) {
	configVersions, err := c.GetVecuConfigurationVersions(ctx, configName)
	if err != nil {
		return "", err
	}

	versions := make([]string, len(configVersions))
	for i, r := range configVersions {
		versions[i] = r.Version
	}

	slices.SortFunc(versions, CompareVersions)

	return versions[len(versions)-1], nil
}
