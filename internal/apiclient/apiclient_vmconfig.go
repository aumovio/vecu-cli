/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/aumovio/vecu-cli/internal/api"
)

// GetVmConfigurationList retrieves all available VM configurations.
func (c *ApiClient) GetVmConfigurationList(ctx context.Context) (*api.ListVMConfigResponse, error) {
	resp, err := c.Api.GetV1VmConfigWithResponse(ctx)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// GetVmConfigurationResources retrieves available resources for VM configuration creation.
func (c *ApiClient) GetVmConfigurationResources(ctx context.Context) (*api.ListVMConfigResourcesResponse, error) {
	resp, err := c.Api.GetV1VmConfigResourcesWithResponse(ctx)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// GetVmConfiguration returns a VM configuration by name and optional version.
func (c *ApiClient) GetVmConfiguration(ctx context.Context, configName api.ConfigName, version api.VMConfigVersion) (*api.VMConfiguration, error) {
	params := api.GetV1VmConfigConfigNameParams{Version: &version}
	if version == "" {
		params.Version = nil
	}

	resp, err := c.Api.GetV1VmConfigConfigNameWithResponse(ctx, configName, &params)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// GetVmConfigurationNames retrieves the names of all VM configurations.
func (c *ApiClient) GetVmConfigurationNames(ctx context.Context) ([]string, error) {
	vmConfigList, err := c.GetVmConfigurationList(ctx)
	if err != nil {
		return nil, err
	}

	var vmConfigNames []string
	for _, config := range *vmConfigList {
		if config.ConfigName != nil {
			vmConfigNames = append(vmConfigNames, string(*config.ConfigName))
		}
	}

	return vmConfigNames, nil
}

// GetVmConfigurationVersions returns all known versions for a VM configuration.
func (c *ApiClient) GetVmConfigurationVersions(ctx context.Context, configName string) ([]api.VMConfigVersionInfo, error) {
	vmConfigList, err := c.GetVmConfigurationList(ctx)
	if err != nil {
		return nil, err
	}

	for _, config := range *vmConfigList {
		if config.ConfigName == nil || string(*config.ConfigName) != configName {
			continue
		}
		if config.Versions == nil {
			return nil, fmt.Errorf("no versions found for VM configuration %q", configName)
		}

		versions := *config.Versions
		slices.SortFunc(versions, func(a, b api.VMConfigVersionInfo) int {
			return cmp.Compare(a.Version, b.Version)
		})
		return versions, nil
	}

	return nil, fmt.Errorf("VM configuration with name %q not found", configName)
}

// CreateVmConfiguration creates a new VM configuration with the specified name, version, and settings.
func (c *ApiClient) CreateVmConfiguration(ctx context.Context, configName api.ConfigName, version api.VMConfigVersion, request api.VMConfigCreateRequest) (*api.VmUploadConfigResponse, error) {
	resp, err := c.Api.PostV1VmConfigConfigNameWithResponse(ctx, configName, &api.PostV1VmConfigConfigNameParams{
		Version: version,
	}, request)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// UpdateVmConfiguration updates an existing VM configuration with a new version and settings.
func (c *ApiClient) UpdateVmConfiguration(ctx context.Context, configName api.ConfigName, version api.VMConfigVersion, request api.VMConfigCreateRequest) (*api.PutV1VmConfigConfigNameResponse, error) {
	resp, err := c.Api.PutV1VmConfigConfigNameWithResponse(ctx, configName, &api.PutV1VmConfigConfigNameParams{
		Version: version,
	}, request)
	if err != nil {
		return nil, err
	}

	switch resp.StatusCode() {
	case 200:
		return resp, nil
	case 400:
		if resp.JSON400 != nil {
			return nil, fmt.Errorf("%s", resp.JSON400.Message)
		}
		return nil, fmt.Errorf("bad request (400): %s", string(resp.Body))
	case 404:
		if resp.JSON404 != nil {
			return nil, fmt.Errorf("%s", resp.JSON404.Message)
		}
		return nil, fmt.Errorf("not found (404): %s", string(resp.Body))
	case 500:
		if resp.JSON500 != nil {
			return nil, fmt.Errorf("%s", resp.JSON500.Message)
		}
		return nil, fmt.Errorf("server error (500): %s", string(resp.Body))
	}

	return nil, fmt.Errorf("unexpected status code: %d: %s", resp.StatusCode(), string(resp.Body))
}

// DeleteVmConfiguration deletes a VM configuration by name.
// If versions is nil or empty, the backend deletes all versions.
func (c *ApiClient) DeleteVmConfiguration(ctx context.Context, configName api.ConfigName, versions []api.VMConfigVersion) (any, error) {
	body := api.DeleteV1VmConfigConfigNameJSONRequestBody{}
	if len(versions) > 0 {
		body.VersionsToDelete = &versions
	}

	resp, err := c.Api.DeleteV1VmConfigConfigNameWithResponse(ctx, configName, body)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// DeleteVmConfigurationVersion deletes a specific version of a VM configuration.
func (c *ApiClient) DeleteVmConfigurationVersion(ctx context.Context, configName api.ConfigName, version api.VMConfigVersion) (*api.VMConfigDeleteAcceptedResponse, error) {
	resp, err := c.Api.DeleteV1VmConfigConfigNameVersionWithResponse(ctx, configName, version, nil)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}
