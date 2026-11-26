/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	apimock "github.com/aumovio/vecu-cli/mocks/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestApiClient_GetVecu(t *testing.T) {
	vecuName := testVecuName
	vecuId := testVecuId
	cases := []struct {
		name       string
		resp       api.GetV1VecuVecuIdOrNameResponse
		mockErr    error
		wantErr    string
		wantVecuId string
	}{
		{
			name: "statuscode 200",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName: vecuName,
					VecuId:      vecuId,
				},
			},
			wantVecuId: vecuId,
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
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
			wantErr: assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.EXPECT().
				GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
				Return(&c.resp, c.mockErr).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.GetVecu(context.Background(), vecuName)
			if c.wantErr != "" {
				assert.Nil(t, resp)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, vecuName, resp.DisplayName)
				assert.Equal(t, c.wantVecuId, resp.VecuId)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetListVecus(t *testing.T) {
	vecuName := testVecuName
	vecuId := testVecuId
	var vecuState api.VECUState
	require.NoError(t, vecuState.FromINACTIVE(api.INACTIVE{})) // Ui -> "Inactive"
	inactive, err := vecuState.AsINACTIVE()
	require.NoError(t, err)
	assert.Equal(t, "Inactive", inactive.Ui)
	configName := testConfigName
	configVersion := "0.0.1"
	vecuCreatedAt := time.Date(2026, 1, 8, 12, 30, 45, 0, time.UTC) // -> "2026-01-08T12:30:45Z"
	var vecuEstimatedStop api.VECUStatusResponse_EstimatedStop
	stopTime := time.Date(2026, 1, 8, 22, 30, 45, 0, time.UTC) // -> "2026-01-08T22:30:45Z"
	require.NoError(t, vecuEstimatedStop.FromVECUStatusResponseEstimatedStop0(api.VECUStatusResponseEstimatedStop0(stopTime)))
	vecuCreatedAtEmpty := time.Time{}
	var vecuEstimatedStopEmpty api.VECUStatusResponse_EstimatedStop
	require.NoError(t, vecuEstimatedStopEmpty.FromVECUStatusResponseEstimatedStop0(api.VECUStatusResponseEstimatedStop0(time.Time{})))
	cases := []struct {
		name    string
		resp    api.GetV1VecuResponse
		wantErr string
	}{
		{
			name: "statuscode 200 timestamps",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: func() *api.ListVECUResponse {
					list := api.ListVECUResponse{
						{
							DisplayName: vecuName,
							VecuId:      vecuId,
							State:       vecuState,
							Configuration: &struct {
								ConfigName   *string              `json:"configName,omitempty"`
								InstanceType *string              `json:"instanceType,omitempty"`
								Partitions   *[]api.PartitionName `json:"partitions,omitempty"`
								Version      *string              `json:"version,omitempty"`
							}{
								ConfigName: StrPtr(configName),
								Version:    StrPtr(configVersion),
							},
							CreatedAt:     &vecuCreatedAt,
							EstimatedStop: &vecuEstimatedStop,
						},
					}
					return &list
				}(),
			},
			wantErr: "",
		},
		{
			name: "statuscode 200 no timestamps",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: func() *api.ListVECUResponse {
					list := api.ListVECUResponse{
						{
							DisplayName: vecuName,
							VecuId:      vecuId,
							State:       vecuState,
							Configuration: &struct {
								ConfigName   *string              `json:"configName,omitempty"`
								InstanceType *string              `json:"instanceType,omitempty"`
								Partitions   *[]api.PartitionName `json:"partitions,omitempty"`
								Version      *string              `json:"version,omitempty"`
							}{
								ConfigName: StrPtr(configName),
								Version:    StrPtr(configVersion),
							},
							CreatedAt:     &vecuCreatedAtEmpty,
							EstimatedStop: &vecuEstimatedStopEmpty,
						},
					}
					return &list
				}(),
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.EXPECT().
				GetV1VecuWithResponse(mock.Anything).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetListVecus(context.Background(), true)
			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, vecuName, (*result)[0].DisplayName)
				assert.Equal(t, vecuId, (*result)[0].VecuId)
				assert.Equal(t, vecuState, (*result)[0].State)
				assert.NotNil(t, (*result)[0].Configuration)
				assert.Equal(t, configName, *(*result)[0].Configuration.ConfigName)
				assert.Equal(t, configVersion, *(*result)[0].Configuration.Version)
				switch c.name {
				case "statuscode 200 timestamps":
					assert.Equal(t, &vecuCreatedAt, (*result)[0].CreatedAt)
					assert.Equal(t, &vecuEstimatedStop, (*result)[0].EstimatedStop)
				case "statuscode 200 no timestamps":
					assert.Equal(t, &vecuCreatedAtEmpty, (*result)[0].CreatedAt)
					assert.Equal(t, &vecuEstimatedStopEmpty, (*result)[0].EstimatedStop)
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetListVecuDisplayNames(t *testing.T) {
	cases := []struct {
		name      string
		resp      api.GetV1VecuResponse
		mockErr   error
		wantErr   string
		wantNames []string
	}{
		{
			name: "statuscode 200 with multiple vecus",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: func() *api.ListVECUResponse {
					list := api.ListVECUResponse{
						{DisplayName: testVecuName + "-1", VecuId: "vecu-test-vecu-1-abcd"},
						{DisplayName: testVecuName + "-2", VecuId: "vecu-test-vecu-2-abcd"},
						{DisplayName: testVecuName + "-3", VecuId: "vecu-test-vecu-3-abcd"},
					}
					return &list
				}(),
			},
			wantNames: []string{testVecuName + "-1", testVecuName + "-2", testVecuName + "-3"},
		},
		{
			name: "statuscode 200 with empty list",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: func() *api.ListVECUResponse {
					list := api.ListVECUResponse{}
					return &list
				}(),
			},
			wantNames: nil,
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VecuResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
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
			mockClient.EXPECT().
				GetV1VecuWithResponse(mock.Anything).
				Return(&c.resp, c.mockErr).Once()

			testClient := &ApiClient{Api: mockClient}

			names, err := testClient.GetListVecuDisplayNames(context.Background())
			if c.wantErr != "" {
				assert.Nil(t, names)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantNames, names)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVecuId(t *testing.T) {
	vecuName := testVecuName
	vecuId := testVecuId
	cases := []struct {
		name    string
		resp    api.GetV1VecuVecuIdOrNameResponse
		mockErr error
		wantErr string
		wantId  string
	}{
		{
			name: "statuscode 200",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName: vecuName,
					VecuId:      vecuId,
				},
			},
			wantId: vecuId,
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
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
			wantErr: assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.EXPECT().
				GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
				Return(&c.resp, c.mockErr).Once()

			testClient := &ApiClient{Api: mockClient}

			id, err := testClient.GetVecuId(context.Background(), vecuName)
			if c.wantErr != "" {
				assert.Empty(t, id)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantId, id)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVecuEstimatedStop(t *testing.T) {
	vecuName := testVecuName
	stopTime := time.Date(2026, 1, 8, 22, 30, 45, 0, time.UTC)
	var estimatedStop api.VECUStatusResponse_EstimatedStop
	require.NoError(t, estimatedStop.FromVECUStatusResponseEstimatedStop0(api.VECUStatusResponseEstimatedStop0(stopTime)))

	cases := []struct {
		name    string
		resp    api.GetV1VecuVecuIdOrNameResponse
		mockErr error
		wantErr string
		wantNil bool
	}{
		{
			name: "statuscode 200 with estimated stop",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName:   vecuName,
					VecuId:        testVecuId,
					EstimatedStop: &estimatedStop,
				},
			},
		},
		{
			name: "statuscode 200 without estimated stop",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName:   vecuName,
					VecuId:        testVecuId,
					EstimatedStop: nil,
				},
			},
			wantNil: true,
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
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
			wantErr: assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.EXPECT().
				GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
				Return(&c.resp, c.mockErr).Once()

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetVecuEstimatedStop(context.Background(), vecuName)
			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
			} else if c.wantNil {
				assert.NoError(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, &estimatedStop, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVecuState(t *testing.T) {
	vecuName := testVecuName

	t.Run("success", func(t *testing.T) {
		var vecuState api.VECUState
		require.NoError(t, vecuState.FromACTIVE(api.ACTIVE{Ui: "Active"}))

		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		resp := &api.GetV1VecuVecuIdOrNameResponse{
			HTTPResponse: GetHttpResponse(200),
			JSON200: &api.VECUStatusResponse{
				DisplayName: vecuName,
				VecuId:      testVecuId,
				State:       vecuState,
			},
		}
		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(resp, nil).Once()

		testClient := &ApiClient{Api: mockClient}
		state, err := testClient.GetVecuState(context.Background(), vecuName)
		assert.NoError(t, err)
		assert.IsType(t, api.ACTIVE{}, state)
		mockClient.AssertExpectations(t)
	})

	t.Run("api error", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(nil, assert.AnError).Once()

		testClient := &ApiClient{Api: mockClient}
		state, err := testClient.GetVecuState(context.Background(), vecuName)
		assert.Equal(t, "", state)
		assert.ErrorIs(t, err, assert.AnError)
		mockClient.AssertExpectations(t)
	})

	t.Run("statuscode 500", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		resp := &api.GetV1VecuVecuIdOrNameResponse{
			HTTPResponse: GetHttpResponse(500),
			JSON500:      &api.ErrorResponse{Message: "internal server error"},
		}
		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(resp, nil).Once()

		testClient := &ApiClient{Api: mockClient}
		state, err := testClient.GetVecuState(context.Background(), vecuName)
		assert.Equal(t, "", state)
		assert.EqualError(t, err, "internal server error")
		mockClient.AssertExpectations(t)
	})
}

func TestApiClient_CreateVecu(t *testing.T) {
	vecuName := testVecuName
	cases := []struct {
		name    string
		resp    api.PostV1VecuResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 202",
			resp: api.PostV1VecuResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.CreateVECUObjectResponse{
					DisplayName: StrPtr(vecuName),
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.PostV1VecuResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PostV1VecuResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PostV1VecuResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PostV1VecuResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PostV1VecuResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
			wantErr: assert.AnError.Error(),
		},
		{
			name: "422 with validation detail",
			resp: api.PostV1VecuResponse{
				HTTPResponse: GetHttpResponse(422),
				Body:         mustJSON(ValidationErrorResponse{Detail: []ValidationDetail{{Msg: "display_name too long"}}}),
			},
			wantErr: "validation error: display_name too long",
		},
		{
			name: "422 with empty detail",
			resp: api.PostV1VecuResponse{
				HTTPResponse: GetHttpResponse(422),
				Body:         mustJSON(ValidationErrorResponse{Detail: []ValidationDetail{}}),
			},
			wantErr: "validation error: unknown issue",
		},
		{
			name: "422 with unparseable body",
			resp: api.PostV1VecuResponse{
				HTTPResponse: GetHttpResponse(422),
				Body:         []byte("not json"),
			},
			wantErr: "unprocessable entity: unable to parse error response",
		},
	}

	// Set createNoWait to true to avoid polling logic for this test
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			createConfig := api.CreateVECUObject{}
			mockClient.
				EXPECT().
				PostV1VecuWithResponse(
					mock.Anything,
					createConfig,
					mock.Anything).
				Return(&c.resp, c.mockErr).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.CreateVecu(context.Background(), createConfig)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, *resp.DisplayName, vecuName, "Expected response display name to match vecuName")
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_DeleteVecu(t *testing.T) {
	vecuName := testVecuName
	cases := []struct {
		name    string
		resp    api.DeleteV1VecuVecuIdOrNameResponse
		mockErr error
		wantErr string
		force   bool
	}{
		{
			name: "statuscode 202",
			resp: api.DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.CommandResponse{
					DisplayName: StrPtr(vecuName),
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 202 force delete",
			resp: api.DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.CommandResponse{
					DisplayName: StrPtr(vecuName),
				},
			},
			force: true,
		},
		{
			name: "statuscode 400",
			resp: api.DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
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
			mockClient.
				EXPECT().
				DeleteV1VecuVecuIdOrNameWithResponse(
					mock.Anything,
					vecuName,
					mock.Anything).
				Return(&c.resp, c.mockErr).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.DeleteVecu(context.Background(), vecuName, c.force)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, *resp.DisplayName, vecuName, "Expected response display name to match vecuName")
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_BulkDeleteVecu(t *testing.T) {
	vecuNames := []string{testVecuName + "1", testVecuName + "2", testVecuName + "3"}
	cases := []struct {
		name    string
		resp    api.DeleteV1VecuResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 207",
			resp: api.DeleteV1VecuResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.DeleteListResponse{
					{
						DisplayName: StrPtr(testVecuName + "1"),
					},
					{
						DisplayName: StrPtr(testVecuName + "2"),
					},
					{
						DisplayName: StrPtr(testVecuName + "3"),
					},
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.DeleteV1VecuResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.DeleteV1VecuResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.DeleteV1VecuResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 500",
			resp: api.DeleteV1VecuResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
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
			mockClient.
				EXPECT().
				DeleteV1VecuWithResponse(
					mock.Anything,
					api.DeleteListObject{
						VecuIdOrNames: vecuNames,
					},
					mock.Anything).
				Return(&c.resp, c.mockErr).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.BulkDeleteVecu(context.Background(), vecuNames)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.resp.JSON207, resp, "Expected response to match")
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_StartVecu(t *testing.T) {
	vecuName := testVecuName
	cases := []struct {
		name               string
		resp               api.PutV1VecuVecuIdOrNameResponse
		wantErr            string
		expectedStatusCode int
	}{
		{
			name: "statuscode 202",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VecuCommandResponse{
					DisplayName: StrPtr(vecuName),
					StatusCode:  IntPtr(http.StatusAccepted),
				},
			},
			wantErr:            "",
			expectedStatusCode: http.StatusAccepted,
		},
		{
			name: "statuscode 207",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.ListCommandResponse{
					{
						DisplayName: StrPtr(vecuName),
						StatusCode:  IntPtr(http.StatusMultiStatus),
					},
				},
			},
			wantErr:            "",
			expectedStatusCode: http.StatusMultiStatus,
		},
		{
			name: "statuscode 400",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.
				EXPECT().
				PutV1VecuVecuIdOrNameWithResponse(
					mock.Anything,
					vecuName,
					mock.MatchedBy(func(params *api.PutV1VecuVecuIdOrNameParams) bool {
						return params.Cmd == api.CmdParameterStart && params.Task == nil && params.Time == nil
					}),
					mock.Anything,
					mock.Anything).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.StartVecu(context.Background(), vecuName)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				for _, r := range resp {
					if assert.NotNil(t, r.DisplayName, "DisplayName should not be nil") {
						assert.Equal(t, vecuName, *r.DisplayName, "Expected response DisplayName to match vecuName")
					}
					if assert.NotNil(t, r.StatusCode, "StatusCode should not be nil") {
						assert.Equal(t, c.expectedStatusCode, *r.StatusCode, "Expected response StatusCode to match statusCode")
					}
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_StopVecu(t *testing.T) {
	vecuName := testVecuName
	cases := []struct {
		name               string
		resp               api.PutV1VecuVecuIdOrNameResponse
		wantErr            string
		expectedStatusCode int
	}{
		{
			name: "statuscode 202",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VecuCommandResponse{
					DisplayName: StrPtr(vecuName),
					StatusCode:  IntPtr(http.StatusAccepted),
				},
			},
			wantErr:            "",
			expectedStatusCode: http.StatusAccepted,
		},
		{
			name: "statuscode 207",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.ListCommandResponse{
					{
						DisplayName: StrPtr(vecuName),
						StatusCode:  IntPtr(http.StatusMultiStatus),
					},
				},
			},
			wantErr:            "",
			expectedStatusCode: http.StatusMultiStatus,
		},
		{
			name: "statuscode 400",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.
				EXPECT().
				PutV1VecuVecuIdOrNameWithResponse(
					mock.Anything,
					vecuName,
					mock.MatchedBy(func(params *api.PutV1VecuVecuIdOrNameParams) bool {
						return params.Cmd == api.CmdParameterStop && params.Task == nil && params.Time == nil
					}),
					mock.Anything,
					mock.Anything).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.StopVecu(context.Background(), vecuName)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				for _, r := range resp {
					if assert.NotNil(t, r.DisplayName, "DisplayName should not be nil") {
						assert.Equal(t, vecuName, *r.DisplayName, "Expected response DisplayName to match vecuName")
					}
					if assert.NotNil(t, r.StatusCode, "StatusCode should not be nil") {
						assert.Equal(t, c.expectedStatusCode, *r.StatusCode, "Expected response StatusCode to match statusCode")
					}
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_ScheduleVecu(t *testing.T) {
	vecuName := testVecuName
	taskStart := api.VecuTaskParameter("start")
	taskStop := api.VecuTaskParameter("stop")
	taskExtend := api.VecuTaskParameter("extend")
	taskCancel := api.VecuTaskParameter("cancel")
	timeIn10s := api.VecuTimeParameter("in:10s")
	timeExtend5m := api.VecuTimeParameter("5m")

	cases := []struct {
		name               string
		task               *api.VecuTaskParameter
		scheduleTime       *api.VecuTimeParameter
		resp               api.PutV1VecuVecuIdOrNameResponse
		wantErr            string
		expectedStatusCode int
	}{
		{
			name:         "statuscode 202 - task start",
			task:         &taskStart,
			scheduleTime: &timeIn10s,
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VecuCommandResponse{
					DisplayName: StrPtr(vecuName),
					StatusCode:  IntPtr(http.StatusAccepted),
				},
			},
			expectedStatusCode: http.StatusAccepted,
		},
		{
			name:         "statuscode 207 - task stop",
			task:         &taskStop,
			scheduleTime: &timeIn10s,
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.ListCommandResponse{
					{
						DisplayName: StrPtr(vecuName),
						StatusCode:  IntPtr(http.StatusMultiStatus),
					},
				},
			},
			expectedStatusCode: http.StatusMultiStatus,
		},
		{
			name:         "statuscode 202 - task extend",
			task:         &taskExtend,
			scheduleTime: &timeExtend5m,
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VecuCommandResponse{
					DisplayName: StrPtr(vecuName),
					StatusCode:  IntPtr(http.StatusAccepted),
				},
			},
			expectedStatusCode: http.StatusAccepted,
		},
		{
			name:         "statuscode 202 - task cancel",
			task:         &taskCancel,
			scheduleTime: nil,
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VecuCommandResponse{
					DisplayName: StrPtr(vecuName),
					StatusCode:  IntPtr(http.StatusAccepted),
				},
			},
			expectedStatusCode: http.StatusAccepted,
		},
		{
			name:         "statuscode 400",
			task:         &taskStart,
			scheduleTime: &timeIn10s,
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name:         "statuscode 401",
			task:         &taskStart,
			scheduleTime: &timeIn10s,
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name:         "statuscode 403",
			task:         &taskStart,
			scheduleTime: &timeIn10s,
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name:         "statuscode 404",
			task:         &taskStart,
			scheduleTime: &timeIn10s,
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name:         "statuscode 500",
			task:         &taskStart,
			scheduleTime: &timeIn10s,
			resp: api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.
				EXPECT().
				PutV1VecuVecuIdOrNameWithResponse(
					mock.Anything,
					vecuName,
					mock.Anything,
					mock.Anything,
					mock.Anything).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.ScheduleVecu(context.Background(), vecuName, c.task, c.scheduleTime)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				for _, r := range resp {
					if assert.NotNil(t, r.DisplayName, "DisplayName should not be nil") {
						assert.Equal(t, vecuName, *r.DisplayName, "Expected response DisplayName to match vecuName")
					}
					if assert.NotNil(t, r.StatusCode, "StatusCode should not be nil") {
						assert.Equal(t, c.expectedStatusCode, *r.StatusCode, "Expected response StatusCode to match statusCode")
					}
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_TriggerCommandEmptyBody_Errors(t *testing.T) {
	vecuName := testVecuName
	cases := []struct {
		name    string
		mockErr error
		resp    *api.PutV1VecuVecuIdOrNameResponse
		wantErr string
	}{
		{
			name:    "api error",
			mockErr: assert.AnError,
			wantErr: assert.AnError.Error(),
		},
		{
			name: "empty response list",
			resp: &api.PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207:      &api.ListCommandResponse{},
			},
			wantErr: "empty response list",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.EXPECT().
				PutV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything, mock.Anything, mock.Anything).
				Return(c.resp, c.mockErr).Once()

			testClient := &ApiClient{Api: mockClient}
			resp, err := testClient.StartVecu(context.Background(), vecuName)
			assert.Nil(t, resp)
			assert.EqualError(t, err, c.wantErr)
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_ExpectVecuState(t *testing.T) {
	vecuName := testVecuName
	cases := []struct {
		name               string
		vecuState          any
		wantErr            error
		wantMsg            any
		paramExpectedState string
		mockError          error
	}{
		{
			name:               "active status expected",
			vecuState:          api.ACTIVE{Ui: "Active"},
			wantErr:            nil,
			wantMsg:            "",
			paramExpectedState: "ACTIVE",
		},
		{
			name:               "active status unexpected",
			vecuState:          api.ACTIVE{Message: StrPtr("unexpected active state"), Ui: "Active"},
			wantErr:            nil,
			wantMsg:            "unexpected active state",
			paramExpectedState: "INACTIVE",
		},
		{
			name:               "active status unexpected without message",
			vecuState:          api.ACTIVE{Ui: "Active"},
			wantErr:            nil,
			wantMsg:            "vecu in active state",
			paramExpectedState: "INACTIVE",
		},
		{
			name:               "inactive status expected",
			vecuState:          api.INACTIVE{Ui: "Inactive"},
			wantErr:            nil,
			wantMsg:            "",
			paramExpectedState: "INACTIVE",
		},
		{
			name:               "inactive status unexpected",
			vecuState:          api.INACTIVE{Message: StrPtr("unexpected inactive state"), Ui: "Inactive"},
			wantErr:            nil,
			wantMsg:            "unexpected inactive state",
			paramExpectedState: "ACTIVE",
		},
		{
			name:               "inactive status unexpected without message",
			vecuState:          api.INACTIVE{Ui: "Inactive"},
			wantErr:            nil,
			wantMsg:            "vecu in inactive state",
			paramExpectedState: "ACTIVE",
		},
		{
			name:               "inprogress status",
			vecuState:          api.INPROGRESS{Message: StrPtr("in progress"), Ui: "In Progress"},
			wantErr:            nil,
			wantMsg:            "in progress",
			paramExpectedState: "ACTIVE",
		},
		{
			name:               "inprogress status without message",
			vecuState:          api.INPROGRESS{Ui: "In Progress"},
			wantErr:            nil,
			wantMsg:            "creation in progress",
			paramExpectedState: "ACTIVE",
		},
		{
			name:               "error status",
			vecuState:          api.ERROR{Message: StrPtr("creation failed"), Ui: "Error"},
			wantErr:            errors.New("creation failed"),
			wantMsg:            "",
			paramExpectedState: "ACTIVE",
		},
		{
			name:               "error status without message",
			vecuState:          api.ERROR{Ui: "Error"},
			wantErr:            errors.New("unknown error"),
			wantMsg:            "",
			paramExpectedState: "ACTIVE",
		},
		{
			name:               "unknown status",
			vecuState:          api.UNKNOWN{Message: StrPtr("unknown status"), Ui: "Unknown"},
			wantErr:            nil,
			wantMsg:            "unknown status",
			paramExpectedState: "ACTIVE",
		},
		{
			name:               "unknown status without message",
			vecuState:          api.UNKNOWN{Ui: "Unknown"},
			wantErr:            nil,
			wantMsg:            "vecu in unknown state",
			paramExpectedState: "ACTIVE",
		},
		{
			name:               "invalid expected state",
			vecuState:          api.ACTIVE{Ui: "Active"},
			wantErr:            fmt.Errorf("expected state must be either 'ACTIVE' or 'INACTIVE', got 'UNKNOWN'"),
			wantMsg:            "",
			paramExpectedState: "UNKNOWN",
		},
		{
			name:               "GetVecuState returns error",
			vecuState:          nil,
			wantErr:            assert.AnError,
			wantMsg:            "",
			paramExpectedState: "ACTIVE",
			mockError:          assert.AnError,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockError != nil {
				mockClient.EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
					Return(nil, c.mockError).Once()
			} else if c.paramExpectedState == "ACTIVE" || c.paramExpectedState == "INACTIVE" {
				rawState, err := json.Marshal(c.vecuState)
				require.NoError(t, err, "failed to marshal vecu state")

				vecuState := api.VECUState{}
				err = vecuState.UnmarshalJSON(rawState)
				require.NoError(t, err, "failed to unmarshal vecu state")

				resp := api.GetV1VecuVecuIdOrNameResponse{
					HTTPResponse: GetHttpResponse(200),
					JSON200: &api.VECUStatusResponse{
						DisplayName: vecuName,
						State:       vecuState,
					},
				}

				mockClient.EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
					Return(&resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			msg := testClient.expectVecuState(context.Background(), vecuName, c.paramExpectedState)
			switch v := msg.(type) {
			case error:
				assert.EqualError(t, v, c.wantErr.Error(), "Expected error for case: %s", c.name)
			case string:
				assert.Equal(t, c.wantMsg, v, "Expected message for case: %s", c.name)
			case nil:
				assert.Nil(t, v, "Expected nil for case: %s", c.name)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

// --- helper for building GetV1VecuVecuIdOrNameResponse with a typed state ---
func vecuStateResponse(state any) *api.GetV1VecuVecuIdOrNameResponse {
	raw, err := json.Marshal(state)
	if err != nil {
		panic(err)
	}
	var vs api.VECUState
	if err := vs.UnmarshalJSON(raw); err != nil {
		panic(err)
	}
	return &api.GetV1VecuVecuIdOrNameResponse{
		HTTPResponse: GetHttpResponse(200),
		JSON200: &api.VECUStatusResponse{
			DisplayName: testVecuName,
			VecuId:      testVecuId,
			State:       vs,
		},
	}
}

func TestApiClient_PollForVecuState(t *testing.T) {
	vecuName := testVecuName

	t.Run("reaches expected state after progress", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		// First call: INPROGRESS -> updateMsg called
		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(vecuStateResponse(api.INPROGRESS{Message: StrPtr("creating"), Ui: "In Progress"}), nil).Once()
		// Second call: ACTIVE -> returns nil
		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(vecuStateResponse(api.ACTIVE{Ui: "Active"}), nil).Once()

		testClient := &ApiClient{Api: mockClient}

		var msgs []string
		err := testClient.PollForVecuState(context.Background(), vecuName, "ACTIVE", func(msg string) {
			msgs = append(msgs, msg)
		})
		assert.NoError(t, err)
		assert.Equal(t, []string{"creating"}, msgs)
		mockClient.AssertExpectations(t)
	})

	t.Run("returns error on error state", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(vecuStateResponse(api.ERROR{Message: StrPtr("creation failed"), Ui: "Error"}), nil).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVecuState(context.Background(), vecuName, "ACTIVE", func(msg string) {})
		assert.EqualError(t, err, "creation failed")
		mockClient.AssertExpectations(t)
	})

	t.Run("returns error on API failure", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(nil, assert.AnError).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVecuState(context.Background(), vecuName, "ACTIVE", func(msg string) {})
		assert.ErrorIs(t, err, assert.AnError)
		mockClient.AssertExpectations(t)
	})
}

func TestApiClient_PollForVecuDisappeared(t *testing.T) {
	vecuName := testVecuName

	t.Run("returns nil on immediate 404", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(&api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			}, nil).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVecuDisappeared(context.Background(), vecuName)
		assert.NoError(t, err)
		mockClient.AssertExpectations(t)
	})

	t.Run("polls then gets 404", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		// First call: still 200 with state
		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(vecuStateResponse(api.INPROGRESS{Message: StrPtr("deleting"), Ui: "In Progress"}), nil).Once()
		// Second call: 404
		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(&api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			}, nil).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVecuDisappeared(context.Background(), vecuName)
		assert.NoError(t, err)
		mockClient.AssertExpectations(t)
	})

	t.Run("returns error on API failure", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(nil, assert.AnError).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVecuDisappeared(context.Background(), vecuName)
		assert.ErrorIs(t, err, assert.AnError)
		mockClient.AssertExpectations(t)
	})

	t.Run("returns error on unexpected status code", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(&api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			}, nil).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVecuDisappeared(context.Background(), vecuName)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get vecu information")
		mockClient.AssertExpectations(t)
	})
}
