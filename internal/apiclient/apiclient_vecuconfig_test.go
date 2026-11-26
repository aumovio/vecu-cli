/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	apimock "github.com/aumovio/vecu-cli/mocks/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestApiClient_GetVecuConfig(t *testing.T) {
	configName := testConfigName
	cases := []struct {
		name       string
		resp       api.GetV1VecuVecuIdOrNameResponse
		mockErr    error
		wantErr    string
		wantConfig string
	}{
		{
			name: "statuscode 200",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					Configuration: &struct {
						ConfigName   *string              `json:"configName,omitempty"`
						InstanceType *string              `json:"instanceType,omitempty"`
						Partitions   *[]api.PartitionName `json:"partitions,omitempty"`
						Version      *string              `json:"version,omitempty"`
					}{
						ConfigName: &configName,
					},
				},
			},
			wantErr:    "",
			wantConfig: configName,
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
		},
		{
			name: "unexpected status code",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.
					EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetVecuConfig(context.Background(), testConfigName)
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Empty(t, result)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Empty(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantConfig, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVecuConfigurationList(t *testing.T) {
	vecuConfigList := api.ListVECUConfigResponse{
		{
			ConfigName: StrPtr(testConfigName),
			Versions: &[]api.ConfigurationVersion{
				{
					Description: "Test configuration",
					Version:     "1.0.0",
				},
				{
					Description: "Test configuration updated",
					Version:     "1.0.1",
				},
			},
		},
		{
			ConfigName: StrPtr(testConfigName + "2"),
			Versions: &[]api.ConfigurationVersion{
				{
					Description: "Test configuration 2 version",
					Version:     "1.0.0",
				},
				{
					Description: "Test configuration 2 updated",
					Version:     "1.0.1",
				},
			},
		},
	}
	cases := []struct {
		name    string
		resp    api.GetV1VecuConfigResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 200",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &vecuConfigList,
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
		},
		{
			name: "unexpected status code",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.
					EXPECT().
					GetV1VecuConfigWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VecuConfigWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.GetVecuConfigurationList(context.Background())
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Nil(t, resp)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, *resp, vecuConfigList, "Expected response to match vecuConfigList")
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVecuConfigurationFileByConfigName(t *testing.T) {
	cases := []struct {
		name     string
		version  string
		resp     api.GetV1VecuConfigConfigNameResponse
		mockErr  error
		wantErr  string
		wantBody string
	}{
		{
			name:    "statuscode 200",
			version: "1.0.0",
			resp: api.GetV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(200),
				Body:         []byte("config-file-content"),
			},
			wantBody: "config-file-content",
		},
		{
			name:    "statuscode 200 with empty version",
			version: "",
			resp: api.GetV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(200),
				Body:         []byte("config-file-content"),
			},
			wantBody: "config-file-content",
		},
		{
			name:    "statuscode 401",
			version: "1.0.0",
			resp: api.GetV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name:    "statuscode 403",
			version: "1.0.0",
			resp: api.GetV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name:    "statuscode 404",
			version: "1.0.0",
			resp: api.GetV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name:    "statuscode 500",
			version: "1.0.0",
			resp: api.GetV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			version: "1.0.0",
			mockErr: assert.AnError,
		},
		{
			name:    "unexpected status code",
			version: "1.0.0",
			resp: api.GetV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)

			paramsMatcher := mock.MatchedBy(func(p *api.GetV1VecuConfigConfigNameParams) bool {
				if c.version == "" {
					return p.Version == nil
				}
				return p.Version != nil && *p.Version == api.Version(c.version)
			})

			if c.mockErr != nil {
				mockClient.
					EXPECT().
					GetV1VecuConfigConfigNameWithResponse(mock.Anything, mock.Anything, paramsMatcher).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VecuConfigConfigNameWithResponse(mock.Anything, mock.Anything, paramsMatcher).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetVecuConfigurationFileByConfigName(context.Background(), testConfigName, api.Version(c.version))
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Nil(t, result)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantBody, string(result))
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_PostVecuConfigurationFile(t *testing.T) {
	uploadResp := &api.UploadConfigResponse{
		Message: "Configuration uploaded successfully",
	}
	cases := []struct {
		name    string
		resp    api.PostV1VecuConfigResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 201",
			resp: api.PostV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(201),
				JSON201:      uploadResp,
			},
		},
		{
			name: "statuscode 400",
			resp: api.PostV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PostV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PostV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PostV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PostV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
		},
		{
			name: "unexpected status code",
			resp: api.PostV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.
					EXPECT().
					PostV1VecuConfigWithBodyWithResponse(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					PostV1VecuConfigWithBodyWithResponse(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.PostVecuConfigurationFile(context.Background(), testConfigName, "application/yaml", strings.NewReader("config-content"))
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Nil(t, result)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, uploadResp, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_DeleteVecuConfigurationFile(t *testing.T) {
	deleteResp := &api.DeleteConfigResponse{
		ConfigName: testConfigName,
		DeletedVersions: []struct {
			Message    string `json:"message"`
			StatusCode int    `json:"statusCode"`
			Version    string `json:"version"`
		}{
			{Message: "deleted", StatusCode: 200, Version: "1.0.0"},
		},
	}
	cases := []struct {
		name    string
		resp    api.DeleteV1VecuConfigConfigNameResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 207",
			resp: api.DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207:      deleteResp,
			},
		},
		{
			name: "statuscode 400",
			resp: api.DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
		},
		{
			name: "unexpected status code",
			resp: api.DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.
					EXPECT().
					DeleteV1VecuConfigConfigNameWithResponse(mock.Anything, mock.Anything, mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					DeleteV1VecuConfigConfigNameWithResponse(mock.Anything, mock.Anything, mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.DeleteVecuConfigurationFile(context.Background(), testConfigName, []api.Version{"1.0.0"})
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Nil(t, result)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, deleteResp, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVecuConfigurationNames(t *testing.T) {
	cases := []struct {
		name      string
		resp      api.GetV1VecuConfigResponse
		mockErr   error
		wantErr   string
		wantNames []string
	}{
		{
			name: "statuscode 200",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListVECUConfigResponse{
					{
						ConfigName: StrPtr(testConfigName),
					},
					{
						ConfigName: StrPtr(testConfigName + "2"),
					},
				},
			},
			wantNames: []string{testConfigName, testConfigName + "2"},
		},
		{
			name: "statuscode 200 empty list",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListVECUConfigResponse{},
			},
			wantNames: nil,
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
		},
		{
			name: "unexpected status code",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.
					EXPECT().
					GetV1VecuConfigWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VecuConfigWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			names, err := testClient.GetVecuConfigurationNames(context.Background())
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Nil(t, names)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Nil(t, names)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantNames, names)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVecuConfigurationVersions(t *testing.T) {
	cases := []struct {
		name         string
		resp         api.GetV1VecuConfigResponse
		mockErr      error
		wantErr      string
		wantVersions []string
	}{
		{
			name: "statuscode 200 sorted versions",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListVECUConfigResponse{
					{
						ConfigName: StrPtr(testConfigName),
						Versions: &[]api.ConfigurationVersion{
							{Description: "Test configuration 3", Version: "3.0.0"},
							{Description: "Test configuration 1", Version: "1.0.0"},
							{Description: "Test configuration 2", Version: "2.0.0"},
						},
					},
				},
			},
			wantVersions: []string{"1.0.0", "2.0.0", "3.0.0"},
		},
		{
			name: "statuscode 200 config not found",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListVECUConfigResponse{
					{
						ConfigName: StrPtr(testConfigName + "2"),
						Versions: &[]api.ConfigurationVersion{
							{Description: "Test configuration", Version: "1.0.0"},
						},
					},
				},
			},
			wantErr: "configuration with name test-config not found",
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
		},
		{
			name: "unexpected status code",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.
					EXPECT().
					GetV1VecuConfigWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VecuConfigWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			versions, err := testClient.GetVecuConfigurationVersions(context.Background(), testConfigName)
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Nil(t, versions)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Nil(t, versions)
			} else {
				assert.NoError(t, err)
				var got []string
				for _, v := range versions {
					got = append(got, v.Version)
				}
				assert.Equal(t, c.wantVersions, got)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetLatestVersionForVecuConfig(t *testing.T) {
	cases := []struct {
		name        string
		resp        api.GetV1VecuConfigResponse
		mockErr     error
		wantErr     string
		wantVersion string
	}{
		{
			name: "statuscode 200 multiple versions",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListVECUConfigResponse{
					{
						ConfigName: StrPtr(testConfigName),
						Versions: &[]api.ConfigurationVersion{
							{Description: "Test configuration 1", Version: "1.0.0"},
							{Description: "Test configuration 3", Version: "3.0.0"},
							{Description: "Test configuration 2", Version: "2.0.0"},
						},
					},
				},
			},
			wantVersion: "3.0.0",
		},
		{
			name: "statuscode 200 semver ordering",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListVECUConfigResponse{
					{
						ConfigName: StrPtr(testConfigName),
						Versions: &[]api.ConfigurationVersion{
							{Description: "Test configuration 1", Version: "1.9.0"},
							{Description: "Test configuration 2", Version: "1.10.0"},
							{Description: "Test configuration 3", Version: "2.0.0"},
						},
					},
				},
			},
			wantVersion: "2.0.0",
		},
		{
			name: "statuscode 200 single version",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListVECUConfigResponse{
					{
						ConfigName: StrPtr(testConfigName),
						Versions: &[]api.ConfigurationVersion{
							{Description: "Test configuration", Version: "1.0.0"},
						},
					},
				},
			},
			wantVersion: "1.0.0",
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
		},
		{
			name: "unexpected status code",
			resp: api.GetV1VecuConfigResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.
					EXPECT().
					GetV1VecuConfigWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VecuConfigWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			version, err := testClient.GetLatestVersionForVecuConfig(context.Background(), testConfigName)
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Empty(t, version)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Empty(t, version)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, c.wantVersion, version)
			mockClient.AssertExpectations(t)
		})
	}
}
