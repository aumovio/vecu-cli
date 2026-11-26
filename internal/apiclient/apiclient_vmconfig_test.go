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

func TestApiClient_CreateVmConfiguration(t *testing.T) {
	request := api.VMConfigCreateRequest{
		ImageId:      "ami-test",
		InstanceType: "t3.large",
		BlockDeviceMappings: []struct {
			DeviceName string `json:"deviceName"`
			Ebs        struct {
				VolumeSize int                                                       `json:"volumeSize"`
				VolumeType api.VMConfigCreateRequestBlockDeviceMappingsEbsVolumeType `json:"volumeType"`
			} `json:"ebs"`
		}{},
	}

	cases := []struct {
		name    string
		resp    api.PostV1VmConfigConfigNameResponse
		mockErr error
		wantErr string
	}{
		{
			name: "success",
			resp: api.PostV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(201),
				JSON201: &api.VmUploadConfigResponse{
					Message: "created",
					Configuration: api.VmConfigurationInstance{
						ConfigName: "test-config",
						Quota:      1,
						Version: api.VmConfigurationVersion{
							Description: "first version",
							Version:     "v1.0.0",
						},
					},
				},
			},
		},
		{
			name: "bad request",
			resp: api.PostV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.BadRequest{Message: "bad request"},
			},
			wantErr: "bad request",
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
				mockClient.EXPECT().
					PostV1VmConfigConfigNameWithResponse(mock.Anything, "test-config", &api.PostV1VmConfigConfigNameParams{Version: "v1.0.0"}, request).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					PostV1VmConfigConfigNameWithResponse(mock.Anything, "test-config", &api.PostV1VmConfigConfigNameParams{Version: "v1.0.0"}, request).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.CreateVmConfiguration(context.Background(), "test-config", "v1.0.0", request)
			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, "test-config", string(result.Configuration.ConfigName))
			assert.Equal(t, "v1.0.0", result.Configuration.Version.Version)
		})
	}
}

func TestApiClient_UpdateVmConfiguration(t *testing.T) {
	request := api.VMConfigCreateRequest{
		ImageId:      "ami-test",
		InstanceType: "t3.large",
		BlockDeviceMappings: []struct {
			DeviceName string `json:"deviceName"`
			Ebs        struct {
				VolumeSize int                                                       `json:"volumeSize"`
				VolumeType api.VMConfigCreateRequestBlockDeviceMappingsEbsVolumeType `json:"volumeType"`
			} `json:"ebs"`
		}{},
	}

	cases := []struct {
		name    string
		resp    api.PutV1VmConfigConfigNameResponse
		mockErr error
		wantErr string
	}{
		{
			name: "success",
			resp: api.PutV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(200),
			},
		},
		{
			name: "bad request",
			resp: api.PutV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.BadRequest{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "not found",
			resp: api.PutV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.NotFound{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "internal error",
			resp: api.PutV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.InternalError{Message: "internal error"},
			},
			wantErr: "internal error",
		},
		{
			name: "unexpected status",
			resp: api.PutV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(418),
				Body:         []byte(""),
			},
			wantErr: "unexpected status code: 418: ",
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
				mockClient.EXPECT().
					PutV1VmConfigConfigNameWithResponse(mock.Anything, "test-config", &api.PutV1VmConfigConfigNameParams{Version: "v1.1.0"}, request).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					PutV1VmConfigConfigNameWithResponse(mock.Anything, "test-config", &api.PutV1VmConfigConfigNameParams{Version: "v1.1.0"}, request).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.UpdateVmConfiguration(context.Background(), "test-config", "v1.1.0", request)
			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, 200, result.StatusCode())
		})
	}
}

func TestApiClient_DeleteVmConfiguration(t *testing.T) {
	cases := []struct {
		name     string
		resp     api.DeleteV1VmConfigConfigNameResponse
		mockErr  error
		wantErr  string
		wantType string
	}{
		{
			name: "success - single delete accepted",
			resp: api.DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &struct {
					ConfigName *string   `json:"configName,omitempty"`
					Message    *string   `json:"message,omitempty"`
					Status     *string   `json:"status,omitempty"`
					Versions   *[]string `json:"versions,omitempty"`
				}{
					ConfigName: ptrString("test-config"),
					Message:    ptrString("delete accepted"),
					Status:     ptrString("pending"),
				},
			},
			wantType: "VMConfigDeleteAcceptedResponse",
		},
		{
			name: "success - multi version delete",
			resp: api.DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.DeleteConfigResponse{
					ConfigName: "test-config",
					DeletedVersions: []struct {
						Message    string `json:"message"`
						StatusCode int    `json:"statusCode"`
						Version    string `json:"version"`
					}{
						{
							Version:    "v1.0.0",
							StatusCode: 200,
							Message:    "deleted",
						},
						{
							Version:    "v1.1.0",
							StatusCode: 200,
							Message:    "deleted",
						},
					},
				},
			},
			wantType: "DeleteConfigResponse",
		},
		{
			name: "bad request",
			resp: api.DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.BadRequest{Message: "invalid name"},
			},
			wantErr: "invalid name",
		},
		{
			name: "unauthorized",
			resp: api.DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.Unauthorized{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "forbidden",
			resp: api.DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.Forbidden{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "not found",
			resp: api.DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.NotFound{Message: "config not found"},
			},
			wantErr: "config not found",
		},
		{
			name: "conflict",
			resp: api.DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(409),
				JSON409:      &api.ErrorResponse{Message: "config in use"},
			},
			wantErr: "config in use",
		},
		{
			name: "internal error",
			resp: api.DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.InternalError{Message: "server error"},
			},
			wantErr: "server error",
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
				mockClient.EXPECT().
					DeleteV1VmConfigConfigNameWithResponse(mock.Anything, "test-config", mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					DeleteV1VmConfigConfigNameWithResponse(mock.Anything, "test-config", mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}
			result, err := testClient.DeleteVmConfiguration(context.Background(), "test-config", nil)

			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)

			switch c.wantType {
			case "VMConfigDeleteAcceptedResponse":
				acceptedResp, ok := result.(*api.VMConfigDeleteAcceptedResponse)
				assert.True(t, ok, "expected VMConfigDeleteAcceptedResponse, got %T", result)
				assert.Equal(t, "test-config", *acceptedResp.ConfigName)
				assert.Equal(t, "delete accepted", *acceptedResp.Message)
			case "DeleteConfigResponse":
				deleteResp, ok := result.(*api.DeleteConfigResponse)
				assert.True(t, ok, "expected DeleteConfigResponse, got %T", result)
				assert.Equal(t, "test-config", deleteResp.ConfigName)
				assert.Len(t, deleteResp.DeletedVersions, 2)
			}
		})
	}
}

func TestApiClient_DeleteVmConfigurationVersion(t *testing.T) {
	cases := []struct {
		name    string
		resp    api.DeleteV1VmConfigConfigNameVersionResponse
		mockErr error
		wantErr string
	}{
		{
			name: "success",
			resp: api.DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &struct {
					ConfigName *string `json:"configName,omitempty"`
					Message    *string `json:"message,omitempty"`
					Status     *string `json:"status,omitempty"`
					Version    *string `json:"version,omitempty"`
				}{
					ConfigName: ptrString("test-config"),
					Message:    ptrString("delete accepted"),
					Status:     ptrString("pending"),
					Version:    ptrString("v1.0.0"),
				},
			},
		},
		{
			name: "bad request",
			resp: api.DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.BadRequest{Message: "invalid version"},
			},
			wantErr: "invalid version",
		},
		{
			name: "unauthorized",
			resp: api.DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.Unauthorized{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "forbidden",
			resp: api.DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.Forbidden{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "not found",
			resp: api.DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.NotFound{Message: "version not found"},
			},
			wantErr: "version not found",
		},
		{
			name: "conflict",
			resp: api.DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: GetHttpResponse(409),
				JSON409:      &api.ErrorResponse{Message: "version in use"},
			},
			wantErr: "version in use",
		},
		{
			name: "internal error",
			resp: api.DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.InternalError{Message: "server error"},
			},
			wantErr: "server error",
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
				mockClient.EXPECT().
					DeleteV1VmConfigConfigNameVersionWithResponse(mock.Anything, "test-config", "v1.0.0", mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					DeleteV1VmConfigConfigNameVersionWithResponse(mock.Anything, "test-config", "v1.0.0", mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}
			result, err := testClient.DeleteVmConfigurationVersion(context.Background(), "test-config", "v1.0.0")

			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, "test-config", *result.ConfigName)
			assert.Equal(t, "delete accepted", *result.Message)
			assert.Equal(t, "v1.0.0", *result.Version)
		})
	}
}

func ptrString(s string) *string {
	return &s
}
