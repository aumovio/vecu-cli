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

	"github.com/aumovio/vecu-cli/internal/api"
	apimock "github.com/aumovio/vecu-cli/mocks/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestApiClient_GetVecuPartitions(t *testing.T) {
	vecuName := testVecuName
	partition1 := testPartitionName + "-a"
	partition2 := testPartitionName + "-b"
	cases := []struct {
		name           string
		resp           api.GetV1VecuVecuIdOrNameResponse
		mockErr        error
		wantErr        string
		wantPartitions []api.DevicePartition
	}{
		{
			name: "statuscode 200 with partitions",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName: vecuName,
					DevicePartitions: &[]api.DevicePartition{
						{PartitionName: partition1},
						{PartitionName: partition2},
					},
				},
			},
			wantPartitions: []api.DevicePartition{
				{PartitionName: partition1},
				{PartitionName: partition2},
			},
		},
		{
			name: "statuscode 200 no partitions",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName: vecuName,
				},
			},
			wantErr: fmt.Sprintf("vECU %s has no partitions", vecuName),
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

			result, err := testClient.GetVecuPartitions(context.Background(), vecuName)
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
				assert.Equal(t, c.wantPartitions, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetListPartitionNames(t *testing.T) {
	vecuName := testVecuName
	cases := []struct {
		name      string
		resp      api.GetV1VecuVecuIdOrNameResponse
		mockErr   error
		wantErr   string
		wantNames []string
	}{
		{
			name: "statuscode 200 with multiple partitions",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName: vecuName,
					DevicePartitions: &[]api.DevicePartition{
						{PartitionName: testPartitionName + "-a"},
						{PartitionName: testPartitionName + "-b"},
						{PartitionName: testPartitionName + "-c"},
					},
				},
			},
			wantNames: []string{testPartitionName + "-a", testPartitionName + "-b", testPartitionName + "-c"},
		},
		{
			name: "statuscode 200 with empty partition list",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName:      vecuName,
					DevicePartitions: &[]api.DevicePartition{},
				},
			},
			wantNames: nil,
		},
		{
			name: "statuscode 200 with no partitions",
			resp: api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName: vecuName,
				},
			},
			wantErr: fmt.Sprintf("vECU %s has no partitions", vecuName),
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
				mockClient.EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			names, err := testClient.GetListPartitionNames(context.Background(), vecuName)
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

func TestApiClient_StopVecuPartition(t *testing.T) {
	vecuName := testVecuName
	vecuId := testVecuId
	vecuPartition := testPartitionName
	cases := []struct {
		name               string
		resp               api.PutV1VecuVecuIdOrNamePartitionResponse
		wantErr            string
		expectedStatusCode int
	}{
		{
			name: "statuscode 202",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.CommandResponse{
					DisplayName: StrPtr(vecuName),
					StatusCode:  IntPtr(http.StatusAccepted),
				},
			},
			wantErr:            "",
			expectedStatusCode: http.StatusAccepted,
		},
		{
			name: "statuscode 400",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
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
				GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
				Return(&api.GetV1VecuVecuIdOrNameResponse{
					HTTPResponse: GetHttpResponse(200),
					JSON200: &api.VECUStatusResponse{
						DisplayName: vecuName,
						VecuId:      vecuId,
					},
				}, nil).Once()

			mockClient.
				EXPECT().
				PutV1VecuVecuIdOrNamePartitionWithResponse(
					mock.Anything,
					vecuId,
					vecuPartition,
					mock.Anything,
					mock.Anything).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.StopVecuPartition(context.Background(), vecuName, vecuPartition)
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

func TestApiClient_StartVecuPartition(t *testing.T) {
	vecuName := testVecuName
	vecuId := testVecuId
	vecuPartition := testPartitionName
	cases := []struct {
		name               string
		resp               api.PutV1VecuVecuIdOrNamePartitionResponse
		wantErr            string
		expectedStatusCode int
	}{
		{
			name: "statuscode 202",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.CommandResponse{
					DisplayName: StrPtr(vecuName),
					StatusCode:  IntPtr(http.StatusAccepted),
				},
			},
			wantErr:            "",
			expectedStatusCode: http.StatusAccepted,
		},
		{
			name: "statuscode 400",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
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
				GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
				Return(&api.GetV1VecuVecuIdOrNameResponse{
					HTTPResponse: GetHttpResponse(200),
					JSON200: &api.VECUStatusResponse{
						DisplayName: vecuName,
						VecuId:      vecuId,
					},
				}, nil).Once()

			mockClient.
				EXPECT().
				PutV1VecuVecuIdOrNamePartitionWithResponse(
					mock.Anything,
					vecuId,
					vecuPartition,
					mock.Anything,
					mock.Anything).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.StartVecuPartition(context.Background(), vecuName, vecuPartition)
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

func TestApiClient_TriggerCommandEmptyBodyVecuPartition_Errors(t *testing.T) {
	vecuName := testVecuName
	vecuId := testVecuId
	vecuPartition := testPartitionName
	cases := []struct {
		name           string
		getVecuMockErr error
		putMockErr     error
		wantErr        string
	}{
		{
			name:           "GetVecuId api error",
			getVecuMockErr: assert.AnError,
			wantErr:        assert.AnError.Error(),
		},
		{
			name:       "PutV1VecuVecuIdOrNamePartition api error",
			putMockErr: assert.AnError,
			wantErr:    assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.getVecuMockErr != nil {
				mockClient.
					EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
					Return(nil, c.getVecuMockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
					Return(&api.GetV1VecuVecuIdOrNameResponse{
						HTTPResponse: GetHttpResponse(200),
						JSON200: &api.VECUStatusResponse{
							DisplayName: vecuName,
							VecuId:      vecuId,
						},
					}, nil).Once()

				mockClient.
					EXPECT().
					PutV1VecuVecuIdOrNamePartitionWithResponse(
						mock.Anything,
						vecuId,
						vecuPartition,
						mock.Anything,
						mock.Anything).
					Return(nil, c.putMockErr).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.StartVecuPartition(context.Background(), vecuName, vecuPartition)
			assert.Nil(t, resp)
			assert.EqualError(t, err, c.wantErr)
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_RestartVecuPartition(t *testing.T) {
	vecuName := testVecuName
	vecuId := testVecuId
	vecuPartition := testPartitionName
	cases := []struct {
		name               string
		resp               api.PutV1VecuVecuIdOrNamePartitionResponse
		wantErr            string
		expectedStatusCode int
	}{
		{
			name: "statuscode 202",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.CommandResponse{
					DisplayName: StrPtr(vecuName),
					StatusCode:  IntPtr(http.StatusAccepted),
				},
			},
			wantErr:            "",
			expectedStatusCode: http.StatusAccepted,
		},
		{
			name: "statuscode 400",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1VecuVecuIdOrNamePartitionResponse{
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
				GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
				Return(&api.GetV1VecuVecuIdOrNameResponse{
					HTTPResponse: GetHttpResponse(200),
					JSON200: &api.VECUStatusResponse{
						DisplayName: vecuName,
						VecuId:      vecuId,
					},
				}, nil).Once()

			mockClient.
				EXPECT().
				PutV1VecuVecuIdOrNamePartitionWithResponse(
					mock.Anything,
					vecuId,
					vecuPartition,
					mock.Anything,
					mock.Anything).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.RestartVecuPartition(context.Background(), vecuName, vecuPartition)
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

func TestApiClient_GetVecuPartitionState(t *testing.T) {
	vecuName := testVecuName
	vecuPartition := testPartitionName
	cases := []struct {
		name      string
		podState  any
		resp      *api.GetV1VecuVecuIdOrNameResponse
		mockError error
		wantState any
		wantErr   string
	}{
		{
			name:      "running state",
			podState:  api.RUNNING{Ui: "Running"},
			wantState: api.RUNNING{Ui: "Running"},
		},
		{
			name:      "pending state",
			podState:  api.PENDING{Ui: "Pending"},
			wantState: api.PENDING{Ui: "Pending"},
		},
		{
			name:      "succeeded state",
			podState:  api.SUCCEEDED{Ui: "Succeeded"},
			wantState: api.SUCCEEDED{Ui: "Succeeded"},
		},
		{
			name:      "failed state",
			podState:  api.FAILED{Ui: "Failed"},
			wantState: api.FAILED{Ui: "Failed"},
		},
		{
			name:      "unknown state",
			podState:  api.UNKNOWN{Ui: "Unknown"},
			wantState: api.UNKNOWN{Ui: "Unknown"},
		},
		{
			name:      "API transport error",
			mockError: assert.AnError,
			wantState: "",
			wantErr:   assert.AnError.Error(),
		},
		{
			name: "HTTP 404 error",
			resp: &api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: assert.AnError.Error()},
			},
			wantState: "",
			wantErr:   assert.AnError.Error(),
		},
		{
			name: "HTTP 500 error",
			resp: &api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: assert.AnError.Error()},
			},
			wantState: "",
			wantErr:   assert.AnError.Error(),
		},
		{
			name: "partition not found",
			resp: &api.GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VECUStatusResponse{
					DisplayName: vecuName,
					VecuId:      testVecuId,
					DevicePartitions: &[]api.DevicePartition{
						{PartitionName: "other-partition"},
					},
				},
			},
			wantState: "",
			wantErr:   fmt.Sprintf("partition %s not found in vECU %s", vecuPartition, vecuName),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)

			if c.mockError != nil {
				mockClient.EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
					Return(nil, c.mockError).Once()
			} else if c.resp != nil {
				mockClient.EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
					Return(c.resp, nil).Once()
			} else {
				mockClient.EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
					Return(vecuPartitionResponse(vecuPartition, c.podState), nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			state, err := testClient.GetVecuPartitionState(context.Background(), vecuName, vecuPartition)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
				assert.Equal(t, c.wantState, state)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.wantState, state)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_ExpectVecuPartitionState(t *testing.T) {
	vecuName := testVecuName
	vecuPartition := testPartitionName
	cases := []struct {
		name               string
		podState           any
		wantErr            error
		wantMsg            any
		paramExpectedState string
		mockError          error
	}{
		{
			name:               "running status expected",
			podState:           api.RUNNING{Ui: "Running"},
			wantErr:            nil,
			wantMsg:            "",
			paramExpectedState: "RUNNING",
		},
		{
			name:               "running status unexpected",
			podState:           api.RUNNING{Message: StrPtr("unexpected running state"), Ui: "Running"},
			wantErr:            nil,
			wantMsg:            "unexpected running state",
			paramExpectedState: "SUCCEEDED",
		},
		{
			name:               "running status unexpected without message",
			podState:           api.RUNNING{Ui: "Running"},
			wantErr:            nil,
			wantMsg:            "vecu partition in running state",
			paramExpectedState: "SUCCEEDED",
		},
		{
			name:               "succeeded status expected",
			podState:           api.SUCCEEDED{Ui: "Succeeded"},
			wantErr:            nil,
			wantMsg:            "",
			paramExpectedState: "SUCCEEDED",
		},
		{
			name:               "succeeded status unexpected",
			podState:           api.SUCCEEDED{Message: StrPtr("unexpected succeeded state"), Ui: "Succeeded"},
			wantErr:            nil,
			wantMsg:            "unexpected succeeded state",
			paramExpectedState: "RUNNING",
		},
		{
			name:               "succeeded status unexpected without message",
			podState:           api.SUCCEEDED{Ui: "Succeeded"},
			wantErr:            nil,
			wantMsg:            "vecu partition in succeeded state",
			paramExpectedState: "RUNNING",
		},
		{
			name:               "pending status",
			podState:           api.PENDING{Message: StrPtr("pending"), Ui: "Pending"},
			wantErr:            nil,
			wantMsg:            "pending",
			paramExpectedState: "RUNNING",
		},
		{
			name:               "pending status without message",
			podState:           api.PENDING{Ui: "Pending"},
			wantErr:            nil,
			wantMsg:            "vecu partition in pending state",
			paramExpectedState: "RUNNING",
		},
		{
			name:               "failed status",
			podState:           api.FAILED{Message: StrPtr(assert.AnError.Error()), Ui: "Failed"},
			wantErr:            assert.AnError,
			wantMsg:            "",
			paramExpectedState: "RUNNING",
		},
		{
			name:               "failed status without message",
			podState:           api.FAILED{Ui: "Failed"},
			wantErr:            errors.New("vecu partition in failed state"),
			wantMsg:            "",
			paramExpectedState: "RUNNING",
		},
		{
			name:               "unknown status",
			podState:           api.UNKNOWN{Message: StrPtr("unknown status"), Ui: "Unknown"},
			wantErr:            nil,
			wantMsg:            "unknown status",
			paramExpectedState: "RUNNING",
		},
		{
			name:               "unknown status without message",
			podState:           api.UNKNOWN{Ui: "Unknown"},
			wantErr:            nil,
			wantMsg:            "vecu parition in unknown state",
			paramExpectedState: "RUNNING",
		},
		{
			name:               "invalid expected state",
			podState:           api.RUNNING{Ui: "Running"},
			wantErr:            fmt.Errorf("expected state must be either 'ACTIVE' or 'INACTIVE', got 'UNKNOWN'"),
			wantMsg:            "",
			paramExpectedState: "UNKNOWN",
		},
		{
			name:               "GetVecuPartitionState returns error",
			podState:           nil,
			wantErr:            assert.AnError,
			wantMsg:            "",
			paramExpectedState: "RUNNING",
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
			} else if c.paramExpectedState == "RUNNING" || c.paramExpectedState == "SUCCEEDED" {
				mockClient.EXPECT().
					GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
					Return(vecuPartitionResponse(vecuPartition, c.podState), nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			msg := testClient.expectVecuPartitionState(context.Background(), vecuName, vecuPartition, c.paramExpectedState)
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

// --- helper for building GetV1VecuVecuIdOrNameResponse with a partition pod state ---
func vecuPartitionResponse(partitionName string, podState any) *api.GetV1VecuVecuIdOrNameResponse {
	raw, err := json.Marshal(podState)
	if err != nil {
		panic(err)
	}
	var ps api.PODState
	if err := ps.UnmarshalJSON(raw); err != nil {
		panic(err)
	}
	return &api.GetV1VecuVecuIdOrNameResponse{
		HTTPResponse: GetHttpResponse(200),
		JSON200: &api.VECUStatusResponse{
			DisplayName: testVecuName,
			VecuId:      testVecuId,
			DevicePartitions: &[]api.DevicePartition{
				{
					PartitionName: partitionName,
					K8sPodStatus:  &ps,
				},
			},
		},
	}
}

func TestApiClient_PollForVecuPartitionState(t *testing.T) {
	vecuName := testVecuName
	vecuPartition := testPartitionName

	t.Run("reaches expected state after progress", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		// First call: PENDING -> updateMsg called
		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(vecuPartitionResponse(vecuPartition, api.PENDING{Message: StrPtr("starting"), Ui: "Pending"}), nil).Once()
		// Second call: RUNNING -> matches expected state, returns nil
		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(vecuPartitionResponse(vecuPartition, api.RUNNING{Ui: "Running"}), nil).Once()

		testClient := &ApiClient{Api: mockClient}

		var msgs []string
		err := testClient.PollForVecuPartitionState(context.Background(), vecuName, vecuPartition, "RUNNING", func(msg string) {
			msgs = append(msgs, msg)
		})
		assert.NoError(t, err)
		assert.Equal(t, []string{"starting"}, msgs)
		mockClient.AssertExpectations(t)
	})

	t.Run("returns error on failed state", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(vecuPartitionResponse(vecuPartition, api.FAILED{Message: StrPtr(assert.AnError.Error()), Ui: "Failed"}), nil).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVecuPartitionState(context.Background(), vecuName, vecuPartition, "RUNNING", func(msg string) {})
		assert.EqualError(t, err, assert.AnError.Error())
		mockClient.AssertExpectations(t)
	})

	t.Run("returns error on API failure", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		mockClient.EXPECT().
			GetV1VecuVecuIdOrNameWithResponse(mock.Anything, vecuName, mock.Anything).
			Return(nil, assert.AnError).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVecuPartitionState(context.Background(), vecuName, vecuPartition, "RUNNING", func(msg string) {})
		assert.EqualError(t, err, assert.AnError.Error())
		mockClient.AssertExpectations(t)
	})
}
