/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	apimock "github.com/aumovio/vecu-cli/mocks/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

const testSecretName = "test-secret"

func TestApiClient_GetSecretList(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name    string
		resp    api.GetV1SecretResponse
		mockErr error
		wantErr string
		wantLen int
	}{
		{
			name: "statuscode 200 empty list",
			resp: api.GetV1SecretResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListSecretResponse{},
			},
			wantLen: 0,
		},
		{
			name: "statuscode 200 with secrets",
			resp: api.GetV1SecretResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListSecretResponse{
					{SecretName: testSecretName, CreatedAt: &now},
				},
			},
			wantLen: 1,
		},
		{
			name: "statuscode 401",
			resp: api.GetV1SecretResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1SecretResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1SecretResponse{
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
			resp: api.GetV1SecretResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().
					GetV1SecretWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					GetV1SecretWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetSecretList(context.Background())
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
				assert.NotNil(t, result)
				assert.Len(t, *result, c.wantLen)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_CreateSecret(t *testing.T) {
	req := api.CreateUpdateSecretRequest{
		SecretName:       testSecretName,
		RegistryUrl:      "my.example.registry.cloud",
		RegistryUsername: "uia12345",
		RegistryPassword: "ExamplePassword123!",
	}
	cases := []struct {
		name    string
		resp    api.PostV1SecretResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 201",
			resp: api.PostV1SecretResponse{
				HTTPResponse: GetHttpResponse(201),
				JSON201:      &api.CreateSecretResponse{Message: "secret created"},
			},
		},
		{
			name: "statuscode 400",
			resp: api.PostV1SecretResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PostV1SecretResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PostV1SecretResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 409",
			resp: api.PostV1SecretResponse{
				HTTPResponse: GetHttpResponse(409),
				JSON409:      &api.ErrorResponse{Message: "conflict"},
			},
			wantErr: "conflict",
		},
		{
			name: "statuscode 500",
			resp: api.PostV1SecretResponse{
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
			resp: api.PostV1SecretResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().
					PostV1SecretWithResponse(mock.Anything, mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					PostV1SecretWithResponse(mock.Anything, mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.CreateSecret(context.Background(), req)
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
				assert.NotNil(t, result)
				assert.Equal(t, "secret created", result.Message)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_UpdateSecret(t *testing.T) {
	req := api.CreateUpdateSecretRequest{
		SecretName:       testSecretName,
		RegistryUrl:      "my.example.registry.cloud",
		RegistryUsername: "uia12345",
		RegistryPassword: "NewPassword456!",
	}
	cases := []struct {
		name    string
		resp    api.PutV1SecretResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 200",
			resp: api.PutV1SecretResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.UpdateSecretResponse{Message: "secret updated"},
			},
		},
		{
			name: "statuscode 400",
			resp: api.PutV1SecretResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PutV1SecretResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1SecretResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1SecretResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1SecretResponse{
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
			resp: api.PutV1SecretResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().
					PutV1SecretWithResponse(mock.Anything, mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					PutV1SecretWithResponse(mock.Anything, mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.UpdateSecret(context.Background(), req)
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
				assert.NotNil(t, result)
				assert.Equal(t, "secret updated", result.Message)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_DeleteSecret(t *testing.T) {
	cases := []struct {
		name    string
		resp    api.DeleteV1SecretResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 200",
			resp: api.DeleteV1SecretResponse{
				HTTPResponse: GetHttpResponse(200),
			},
		},
		{
			name: "statuscode 204",
			resp: api.DeleteV1SecretResponse{
				HTTPResponse: GetHttpResponse(204),
			},
		},
		{
			name: "statuscode 400",
			resp: api.DeleteV1SecretResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.DeleteV1SecretResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.DeleteV1SecretResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.DeleteV1SecretResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.DeleteV1SecretResponse{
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
			resp: api.DeleteV1SecretResponse{
				HTTPResponse: GetHttpResponse(418),
			},
			wantErr: fmt.Sprintf("unexpected status code: %d", 418),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().
					DeleteV1SecretWithResponse(mock.Anything, mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					DeleteV1SecretWithResponse(mock.Anything, mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			err := testClient.DeleteSecret(context.Background(), testSecretName)
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				return
			}
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetSecretNames(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name      string
		resp      api.GetV1SecretResponse
		mockErr   error
		wantErr   string
		wantNames []string
	}{
		{
			name: "returns secret names",
			resp: api.GetV1SecretResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListSecretResponse{
					{SecretName: "secret-a", CreatedAt: &now},
					{SecretName: "secret-b", CreatedAt: &now},
				},
			},
			wantNames: []string{"secret-a", "secret-b"},
		},
		{
			name: "empty list",
			resp: api.GetV1SecretResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListSecretResponse{},
			},
			wantNames: []string{},
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().
					GetV1SecretWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					GetV1SecretWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			names, err := testClient.GetSecretNames(context.Background())
			if c.mockErr != nil {
				assert.ErrorIs(t, err, c.mockErr)
				assert.Nil(t, names)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, c.wantNames, names)
			mockClient.AssertExpectations(t)
		})
	}
}
