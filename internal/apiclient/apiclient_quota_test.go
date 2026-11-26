/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"fmt"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	apimock "github.com/aumovio/vecu-cli/mocks/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestApiClient_SetQuotaVecuConfiguration(t *testing.T) {
	cases := []struct {
		name          string
		resp          api.PutV1QuotaConfigNameResponse
		mockErr       error
		wantErr       string
		expectedQuota int
	}{
		{
			name: "statuscode 200 unlimited quota (-1)",
			resp: api.PutV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.PutQuotaResponse{
					QuotaForThisVecuConfig: api.QuotaValue(-1),
				},
			},
			wantErr:       "",
			expectedQuota: -1,
		},
		{
			name: "statuscode 200 disabled quota (0)",
			resp: api.PutV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.PutQuotaResponse{
					QuotaForThisVecuConfig: api.QuotaValue(0),
				},
			},
			wantErr:       "",
			expectedQuota: 0,
		},
		{
			name: "statuscode 200 single instance (1)",
			resp: api.PutV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.PutQuotaResponse{
					QuotaForThisVecuConfig: api.QuotaValue(1),
				},
			},
			wantErr:       "",
			expectedQuota: 1,
		},
		{
			name: "statuscode 401",
			resp: api.PutV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1QuotaConfigNameResponse{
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
			resp: api.PutV1QuotaConfigNameResponse{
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
					PutV1QuotaConfigNameWithResponse(mock.Anything, api.ConfigName(testConfigName), mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					PutV1QuotaConfigNameWithResponse(mock.Anything, api.ConfigName(testConfigName), mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.SetQuotaVecuConfiguration(context.Background(), testConfigName,
				api.PutV1QuotaConfigNameJSONRequestBody{QuotaForThisVecuConfig: api.QuotaValue(c.expectedQuota)})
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
				assert.Equal(t, c.expectedQuota, int(result.QuotaForThisVecuConfig))
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetQuotaVecuConfiguration(t *testing.T) {
	cases := []struct {
		name          string
		resp          api.GetV1QuotaConfigNameResponse
		mockErr       error
		wantErr       string
		expectedQuota int
	}{
		{
			name: "statuscode 200",
			resp: api.GetV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.GetQuotaResponse{
					QuotaForThisVecuConfig: api.QuotaValue(-1),
					RemainingAllowance:     api.QuotaValue(-1),
				},
			},
			wantErr:       "",
			expectedQuota: -1,
		},
		{
			name: "statuscode 400",
			resp: api.GetV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1QuotaConfigNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1QuotaConfigNameResponse{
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
			resp: api.GetV1QuotaConfigNameResponse{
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
					GetV1QuotaConfigNameWithResponse(mock.Anything, api.ConfigName(testConfigName), mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					GetV1QuotaConfigNameWithResponse(mock.Anything, api.ConfigName(testConfigName), mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetQuotaVecuConfiguration(context.Background(), testConfigName)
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
				assert.Equal(t, c.expectedQuota, int(result.QuotaForThisVecuConfig))
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetQuota(t *testing.T) {
	cases := []struct {
		name    string
		resp    api.GetV1QuotaResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 200",
			resp: api.GetV1QuotaResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListGetQuotasResponse{
					DefaultQuotaForVecuConfigs:       api.QuotaValue(-1),
					QuotaForCustomConfigurationVecus: api.QuotaValue(-1),
				},
			},
		},
		{
			name: "statuscode 400",
			resp: api.GetV1QuotaResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1QuotaResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1QuotaResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1QuotaResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1QuotaResponse{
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
			resp: api.GetV1QuotaResponse{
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
					GetV1QuotaWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					GetV1QuotaWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetQuota(context.Background())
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
				assert.Equal(t, -1, int(result.DefaultQuotaForVecuConfigs))
				assert.Equal(t, -1, int(result.QuotaForCustomConfigurationVecus))
			}
			mockClient.AssertExpectations(t)
		})
	}
}
