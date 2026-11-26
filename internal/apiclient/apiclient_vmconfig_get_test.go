/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	apimock "github.com/aumovio/vecu-cli/mocks/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestApiClient_GetVmConfigurationList(t *testing.T) {
	cfgName := api.ConfigName("test-config")

	cases := []struct {
		name    string
		resp    api.GetV1VmConfigResponse
		mockErr error
		wantErr string
	}{
		{
			name: "success",
			resp: api.GetV1VmConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListVMConfigResponse{{ConfigName: &cfgName}},
			},
		},
		{
			name: "unauthorized",
			resp: api.GetV1VmConfigResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "server error",
			resp: api.GetV1VmConfigResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal error"},
			},
			wantErr: "internal error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
			wantErr: assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().GetV1VmConfigWithResponse(mock.Anything).Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().GetV1VmConfigWithResponse(mock.Anything).Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}
			result, err := testClient.GetVmConfigurationList(context.Background())

			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
		})
	}
}

func TestApiClient_GetVmConfigurationResources(t *testing.T) {
	cases := []struct {
		name    string
		resp    api.GetV1VmConfigResourcesResponse
		mockErr error
		wantErr string
	}{
		{
			name: "success",
			resp: api.GetV1VmConfigResourcesResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListVMConfigResourcesResponse{},
			},
		},
		{
			name: "unauthorized",
			resp: api.GetV1VmConfigResourcesResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
			wantErr: assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().GetV1VmConfigResourcesWithResponse(mock.Anything).Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().GetV1VmConfigResourcesWithResponse(mock.Anything).Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}
			result, err := testClient.GetVmConfigurationResources(context.Background())

			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
		})
	}
}

func TestApiClient_GetVmConfiguration(t *testing.T) {
	cfgName := api.ConfigName("test-config")

	cases := []struct {
		name    string
		version api.VMConfigVersion
		resp    api.GetV1VmConfigConfigNameResponse
		mockErr error
		wantErr string
	}{
		{
			name:    "success with version",
			version: "v1.0.0",
			resp: api.GetV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.VMConfiguration{},
			},
		},
		{
			name:    "success without version",
			version: "",
			resp: api.GetV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.VMConfiguration{},
			},
		},
		{
			name:    "not found",
			version: "v1.0.0",
			resp: api.GetV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name:    "api error",
			version: "v1.0.0",
			mockErr: assert.AnError,
			wantErr: assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().GetV1VmConfigConfigNameWithResponse(mock.Anything, cfgName, mock.Anything).Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().GetV1VmConfigConfigNameWithResponse(mock.Anything, cfgName, mock.Anything).Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}
			result, err := testClient.GetVmConfiguration(context.Background(), cfgName, c.version)

			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
		})
	}
}

func TestApiClient_GetVmConfigurationNames(t *testing.T) {
	cfgName1 := api.ConfigName("config-a")
	cfgName2 := api.ConfigName("config-b")

	cases := []struct {
		name    string
		resp    api.GetV1VmConfigResponse
		mockErr error
		wantErr string
		want    []string
	}{
		{
			name: "success",
			resp: api.GetV1VmConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListVMConfigResponse{{ConfigName: &cfgName1}, {ConfigName: &cfgName2}},
			},
			want: []string{"config-a", "config-b"},
		},
		{
			name: "success with nil config name skipped",
			resp: api.GetV1VmConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListVMConfigResponse{{ConfigName: &cfgName1}, {ConfigName: nil}},
			},
			want: []string{"config-a"},
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
			wantErr: assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().GetV1VmConfigWithResponse(mock.Anything).Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().GetV1VmConfigWithResponse(mock.Anything).Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}
			result, err := testClient.GetVmConfigurationNames(context.Background())

			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.want, result)
			}
		})
	}
}

func TestApiClient_GetVmConfigurationVersions(t *testing.T) {
	cfgName := api.ConfigName("test-config")
	otherName := api.ConfigName("other")

	cases := []struct {
		name    string
		resp    api.GetV1VmConfigResponse
		mockErr error
		wantErr string
		wantLen int
	}{
		{
			name: "success - sorted by version",
			resp: api.GetV1VmConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListVMConfigResponse{{
					ConfigName: &cfgName,
					Versions:   &[]api.VMConfigVersionInfo{{Version: "2.0.0"}, {Version: "1.0.0"}},
				}},
			},
			wantLen: 2,
		},
		{
			name: "config not found",
			resp: api.GetV1VmConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListVMConfigResponse{{ConfigName: &otherName}},
			},
			wantErr: "VM configuration with name \"test-config\" not found",
		},
		{
			name: "no versions",
			resp: api.GetV1VmConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListVMConfigResponse{{ConfigName: &cfgName, Versions: nil}},
			},
			wantErr: "no versions found for VM configuration \"test-config\"",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
			wantErr: assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().GetV1VmConfigWithResponse(mock.Anything).Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().GetV1VmConfigWithResponse(mock.Anything).Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}
			result, err := testClient.GetVmConfigurationVersions(context.Background(), "test-config")

			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Len(t, result, c.wantLen)
				// Should be sorted
				if c.wantLen >= 2 {
					assert.Equal(t, "1.0.0", result[0].Version)
					assert.Equal(t, "2.0.0", result[1].Version)
				}
			}
		})
	}
}
