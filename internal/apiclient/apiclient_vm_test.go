/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"testing"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	apimock "github.com/aumovio/vecu-cli/mocks/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestApiClient_GetListVms(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	vmIp := StrPtr("10.35.159.162")
	vmUsername := "testuser"
	vmStatus := api.VMStatusStopped
	vmStatusDetails := "User initiated shutdown"
	var vmStartedAt api.VmStatusResponse_StartedAt
	startTime := time.Date(2026, 1, 8, 12, 30, 45, 0, time.UTC) // -> "2026-01-08T12:30:45Z"
	require.NoError(t, vmStartedAt.FromVmStatusResponseStartedAt0(api.VmStatusResponseStartedAt0(startTime)))
	var vmEstimatedStop api.VmStatusResponse_EstimatedStop
	stopTime := time.Date(2026, 1, 8, 22, 30, 45, 0, time.UTC) // -> "2026-01-08T22:30:45Z"
	require.NoError(t, vmEstimatedStop.FromVmStatusResponseEstimatedStop0(api.VmStatusResponseEstimatedStop0(stopTime)))
	var vmStartedAtEmpty api.VmStatusResponse_StartedAt
	require.NoError(t, vmStartedAtEmpty.FromVmStatusResponseStartedAt0(api.VmStatusResponseStartedAt0(time.Time{})))
	var vmEstimatedStopEmpty api.VmStatusResponse_EstimatedStop
	require.NoError(t, vmEstimatedStopEmpty.FromVmStatusResponseEstimatedStop0(api.VmStatusResponseEstimatedStop0(time.Time{})))
	cases := []struct {
		name    string
		resp    api.GetV1VmResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 200 timestamps",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: func() *api.ListvmResponse {
					list := api.ListvmResponse{
						{
							Name:          vmName,
							VmId:          vmId,
							IpAddress:     vmIp,
							Username:      vmUsername,
							Status:        api.VMStatus(vmStatus),
							StatusDetails: vmStatusDetails,
							StartedAt:     vmStartedAt,
							EstimatedStop: &vmEstimatedStop,
						},
					}
					return &list
				}(),
			},
			wantErr: "",
		},
		{
			name: "statuscode 200 no timestamps",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: func() *api.ListvmResponse {
					list := api.ListvmResponse{
						{
							Name:          vmName,
							VmId:          vmId,
							IpAddress:     vmIp,
							Username:      vmUsername,
							Status:        api.VMStatus(vmStatus),
							StatusDetails: vmStatusDetails,
							StartedAt:     vmStartedAtEmpty,
							EstimatedStop: &vmEstimatedStopEmpty,
						},
					}
					return &list
				}(),
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(404),
			},
			wantErr: "unexpected status code: 404",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VmResponse{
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
			if c.mockErr != nil {
				mockClient.EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetListVms(context.Background(), true)
			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, vmName, (*result)[0].Name)
				assert.Equal(t, vmId, (*result)[0].VmId)
				assert.Equal(t, vmIp, (*result)[0].IpAddress)
				assert.Equal(t, vmStatus, (*result)[0].Status)
				assert.Equal(t, vmStatusDetails, (*result)[0].StatusDetails)
				switch c.name {
				case "statuscode 200 timestamps":
					assert.Equal(t, vmStartedAt, (*result)[0].StartedAt)
					assert.Equal(t, &vmEstimatedStop, (*result)[0].EstimatedStop)
				case "statuscode 200 no timestamps":
					s0, err := (*result)[0].StartedAt.AsVmStatusResponseStartedAt0()
					require.NoError(t, err)
					assert.True(t, time.Time(s0).IsZero(), "Expected StartedAt to be zero-time")

					e0, err := (*result)[0].EstimatedStop.AsVmStatusResponseEstimatedStop0()
					require.NoError(t, err)
					assert.True(t, time.Time(e0).IsZero(), "Expected EstimatedStop to be zero-time")
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetListVmDisplayNames(t *testing.T) {
	cases := []struct {
		name      string
		resp      api.GetV1VmResponse
		mockErr   error
		wantErr   string
		wantNames []api.VMDisplayName
	}{
		{
			name: "success with one VM",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListvmResponse{
					{Name: testVmName, VmId: testVmId},
				},
			},
			wantNames: []api.VMDisplayName{testVmName},
		},
		{
			name: "success with multiple VMs",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListvmResponse{
					{Name: "testvm1", VmId: testVmId},
					{Name: "testvm2", VmId: "i-1234567890abcdef1"},
					{Name: "testvm3", VmId: "i-1234567890abcdef2"},
				},
			},
			wantNames: []api.VMDisplayName{"testvm1", "testvm2", "testvm3"},
		},
		{
			name: "success with no VMs",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListvmResponse{},
			},
			wantNames: nil,
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(404),
			},
			wantErr: "unexpected status code: 404",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VmResponse{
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
			if c.mockErr != nil {
				mockClient.EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			names, err := testClient.GetListVmDisplayNames(context.Background())
			if c.wantErr != "" {
				assert.Nil(t, names)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				if c.wantNames != nil {
					assert.NotNil(t, names)
				}
				assert.Equal(t, c.wantNames, names)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVmInfo(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	vmIp := StrPtr("10.35.159.162")
	vmUsername := "testuser"
	vmStatus := api.VMStatusStopped
	vmStatusDetails := "User initiated shutdown"
	var vmStartedAt api.VmStatusResponse_StartedAt
	startTime := time.Date(2026, 1, 8, 12, 30, 45, 0, time.UTC) // -> "2026-01-08T12:30:45Z"
	require.NoError(t, vmStartedAt.FromVmStatusResponseStartedAt0(api.VmStatusResponseStartedAt0(startTime)))
	var vmEstimatedStop api.VmStatusResponse_EstimatedStop
	stopTime := time.Date(2026, 1, 8, 22, 30, 45, 0, time.UTC) // -> "2026-01-08T22:30:45Z"
	require.NoError(t, vmEstimatedStop.FromVmStatusResponseEstimatedStop0(api.VmStatusResponseEstimatedStop0(stopTime)))
	var vmStartedAtEmpty api.VmStatusResponse_StartedAt
	require.NoError(t, vmStartedAtEmpty.FromVmStatusResponseStartedAt0(api.VmStatusResponseStartedAt0(time.Time{})))
	var vmEstimatedStopEmpty api.VmStatusResponse_EstimatedStop
	require.NoError(t, vmEstimatedStopEmpty.FromVmStatusResponseEstimatedStop0(api.VmStatusResponseEstimatedStop0(time.Time{})))
	canGenerateRdp := BoolPtr(true)
	cases := []struct {
		name        string
		resp        api.GetV1VmVmIdResponse
		listMockErr error
		infoMockErr error
		wantErr     string
	}{
		{
			name: "statuscode 200 timestamps",
			resp: api.GetV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VmStatusResponse{
					Name:           vmName,
					VmId:           vmId,
					IpAddress:      vmIp,
					Username:       vmUsername,
					Status:         api.VMStatus(vmStatus),
					StatusDetails:  vmStatusDetails,
					StartedAt:      vmStartedAt,
					EstimatedStop:  &vmEstimatedStop,
					CanGenerateRdp: canGenerateRdp,
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 200 no timestamps",
			resp: api.GetV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.VmStatusResponse{
					Name:           vmName,
					VmId:           vmId,
					IpAddress:      vmIp,
					Username:       vmUsername,
					Status:         api.VMStatus(vmStatus),
					StatusDetails:  vmStatusDetails,
					StartedAt:      vmStartedAtEmpty,
					EstimatedStop:  &vmEstimatedStopEmpty,
					CanGenerateRdp: canGenerateRdp,
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.GetV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.GetV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name:        "GetVmId api error",
			listMockErr: assert.AnError,
			wantErr:     "failed to list VMs: " + assert.AnError.Error(),
		},
		{
			name:        "GetVmInfo api error",
			infoMockErr: assert.AnError,
			wantErr:     assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.listMockErr != nil {
				mockClient.
					EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(nil, c.listMockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(&api.GetV1VmResponse{
						HTTPResponse: GetHttpResponse(200),
						JSON200: &api.ListvmResponse{
							{
								Name:           vmName,
								VmId:           vmId,
								IpAddress:      vmIp,
								Username:       vmUsername,
								Status:         api.VMStatus(vmStatus),
								StatusDetails:  vmStatusDetails,
								StartedAt:      vmStartedAt,
								EstimatedStop:  &vmEstimatedStop,
								CanGenerateRdp: canGenerateRdp,
							},
						},
					}, nil).Once()

				if c.infoMockErr != nil {
					mockClient.
						EXPECT().
						GetV1VmVmIdWithResponse(
							mock.Anything,
							vmId,
							mock.Anything,
						).
						Return(nil, c.infoMockErr).Once()
				} else {
					mockClient.
						EXPECT().
						GetV1VmVmIdWithResponse(
							mock.Anything,
							vmId,
							mock.Anything,
						).
						Return(&c.resp, nil).Once()
				}
			}

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.GetVmInfo(context.Background(), vmName)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				if assert.NotNil(t, resp.Name, "Name should not be nil") {
					assert.Equal(t, vmName, resp.Name, "Expected response Name to match vmName")
				}
				if assert.NotNil(t, resp.VmId, "VmId should not be nil") {
					assert.Equal(t, vmId, resp.VmId, "Expected response VmId to match vmId")
				}
				if assert.NotNil(t, resp.IpAddress, "IpAddress should not be nil") {
					assert.Equal(t, vmIp, resp.IpAddress, "Expected response IpAddress to match vmIp")
				}
				if assert.NotNil(t, resp.Username, "Username should not be nil") {
					assert.Equal(t, vmUsername, resp.Username, "Expected response Username to match vmUsername")
				}
				if assert.NotNil(t, resp.Status, "Status should not be nil") {
					assert.Equal(t, api.VMStatus(vmStatus), resp.Status, "Expected response Status to match")
				}
				if assert.NotNil(t, resp.StatusDetails, "StatusDetails should not be nil") {
					assert.Equal(t, vmStatusDetails, resp.StatusDetails, "Expected StatusDetails to match")
				}
				if assert.NotNil(t, resp.CanGenerateRdp, "CanGenerateRdp should not be nil") {
					assert.Equal(t, canGenerateRdp, resp.CanGenerateRdp, "Expected CanGenerateRdp to match")
				}
				switch c.name {
				case "statuscode 200 timestamps":
					if assert.NotNil(t, resp.StartedAt, "StartedAt should not be nil") {
						s0, err2 := resp.StartedAt.AsVmStatusResponseStartedAt0()
						require.NoError(t, err2)
						assert.Equal(t, startTime, time.Time(s0), "Expected StartedAt to match provided timestamp")
					}
					if assert.NotNil(t, resp.EstimatedStop, "EstimatedStop should not be nil") {
						e0, err3 := resp.EstimatedStop.AsVmStatusResponseEstimatedStop0()
						require.NoError(t, err3)
						assert.Equal(t, stopTime, time.Time(e0), "Expected EstimatedStop to match provided timestamp")
					}
				case "statuscode 200 no timestamps":
					if assert.NotNil(t, resp.StartedAt, "StartedAt should not be nil") {
						s0, err2 := resp.StartedAt.AsVmStatusResponseStartedAt0()
						require.NoError(t, err2)
						assert.True(t, time.Time(s0).IsZero(), "Expected StartedAt to be zero-time")
					}
					if assert.NotNil(t, resp.EstimatedStop, "EstimatedStop should not be nil") {
						e0, err3 := resp.EstimatedStop.AsVmStatusResponseEstimatedStop0()
						require.NoError(t, err3)
						assert.True(t, time.Time(e0).IsZero(), "Expected EstimatedStop to be zero-time")
					}
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVmId(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	cases := []struct {
		name    string
		vmList  []api.VmStatusResponse
		mockErr error
		wantID  *api.VmId
		wantErr string
	}{
		{
			name: "VM found",
			vmList: []api.VmStatusResponse{
				{Name: vmName, VmId: vmId},
			},
			wantID:  &vmId,
			wantErr: "",
		},
		{
			name:    "VM not found in list",
			vmList:  []api.VmStatusResponse{},
			wantID:  nil,
			wantErr: "VM with name 'testvm' not found",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
			wantErr: "failed to list VMs: " + assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(&api.GetV1VmResponse{
						HTTPResponse: GetHttpResponse(200),
						JSON200: func() *api.ListvmResponse {
							list := api.ListvmResponse(c.vmList)
							return &list
						}(),
					}, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			id, err := testClient.GetVmId(context.Background(), vmName)
			if c.wantErr != "" {
				assert.Nil(t, id)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, id)
				assert.Equal(t, *c.wantID, *id)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_GetVmEstimatedStop(t *testing.T) {
	vmName := testVmName
	vmStopTime := time.Date(2026, 1, 8, 22, 30, 45, 0, time.UTC) // -> "2026-01-08T22:30:45Z"
	var vmEstimatedStop api.VmStatusResponse_EstimatedStop
	require.NoError(t, vmEstimatedStop.FromVmStatusResponseEstimatedStop0(api.VmStatusResponseEstimatedStop0(vmStopTime)))

	cases := []struct {
		name              string
		vmList            []api.VmStatusResponse
		mockErr           error
		wantEstimatedStop *api.VmStatusResponse_EstimatedStop
		wantErr           string
	}{
		{
			name: "estimated VM stop found",
			vmList: []api.VmStatusResponse{
				{Name: vmName, EstimatedStop: &vmEstimatedStop},
			},
			wantEstimatedStop: &vmEstimatedStop,
			wantErr:           "",
		},
		{
			name: "estimated VM stop not found",
			vmList: []api.VmStatusResponse{
				{Name: vmName, EstimatedStop: nil},
			},
			wantEstimatedStop: nil,
			wantErr:           "",
		},
		{
			name:    "VM not found",
			vmList:  []api.VmStatusResponse{},
			wantErr: "VM with name 'testvm' not found",
		},
		{
			name:    "api error",
			mockErr: assert.AnError,
			wantErr: "failed to list VMs: " + assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.mockErr != nil {
				mockClient.EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(&api.GetV1VmResponse{
						HTTPResponse: GetHttpResponse(200),
						JSON200: func() *api.ListvmResponse {
							list := api.ListvmResponse(c.vmList)
							return &list
						}(),
					}, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			estimatedStop, err := testClient.GetVmEstimatedStop(context.Background(), vmName)
			if c.wantErr != "" {
				assert.Nil(t, estimatedStop)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				if c.wantEstimatedStop != nil {
					assert.NotNil(t, estimatedStop)
					assert.Equal(t, *c.wantEstimatedStop, *estimatedStop)
				} else {
					assert.Nil(t, estimatedStop)
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_StartVm(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	cases := []struct {
		name    string
		resp    api.PutV1VmVmIdResponse
		wantErr string
	}{
		{
			name: "statuscode 202",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusRunning)),
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 207",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.VmListCommandResponse{
					{
						Name:   StrPtr(vmName),
						VmId:   StrPtr(vmId),
						Status: StrPtr(string(api.VMStatusRunning)),
					},
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1VmVmIdResponse{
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
				GetV1VmWithResponse(mock.Anything).
				Return(&api.GetV1VmResponse{
					HTTPResponse: GetHttpResponse(200),
					JSON200: &api.ListvmResponse{
						{
							VmId: vmId,
							Name: vmName,
						},
					},
				}, nil).Once()

			mockClient.
				EXPECT().
				PutV1VmVmIdWithResponse(
					mock.Anything,
					vmId,
					mock.Anything,
				).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.StartVm(context.Background(), vmName)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				for _, r := range resp {
					if assert.NotNil(t, r.Name, "Name should not be nil") {
						assert.Equal(t, vmName, *r.Name, "Expected response Name to match vmName")
					}
					if assert.NotNil(t, r.VmId, "VmId should not be nil") {
						assert.Equal(t, vmId, *r.VmId, "Expected response VmId to match vmId")
					}
					if assert.NotNil(t, r.Status, "Status should not be nil") {
						assert.Equal(t, string(api.VMStatusRunning), *r.Status, "Expected response Status to match string(api.VMStatusRunning)")
					}
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_StopVm(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	cases := []struct {
		name    string
		resp    api.PutV1VmVmIdResponse
		wantErr string
	}{
		{
			name: "statuscode 202",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusStopping)),
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 207",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.VmListCommandResponse{
					{
						Name:   StrPtr(vmName),
						VmId:   StrPtr(vmId),
						Status: StrPtr(string(api.VMStatusStopping)),
					},
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1VmVmIdResponse{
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
				GetV1VmWithResponse(mock.Anything).
				Return(&api.GetV1VmResponse{
					HTTPResponse: GetHttpResponse(200),
					JSON200: &api.ListvmResponse{
						{
							VmId: vmId,
							Name: vmName,
						},
					},
				}, nil).Once()

			mockClient.
				EXPECT().
				PutV1VmVmIdWithResponse(
					mock.Anything,
					vmId,
					mock.Anything,
				).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.StopVm(context.Background(), vmName)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				for _, r := range resp {
					if assert.NotNil(t, r.Name, "Name should not be nil") {
						assert.Equal(t, vmName, *r.Name, "Expected response Name to match vmName")
					}
					if assert.NotNil(t, r.VmId, "VmId should not be nil") {
						assert.Equal(t, vmId, *r.VmId, "Expected response VmId to match vmId")
					}
					if assert.NotNil(t, r.Status, "Status should not be nil") {
						assert.Equal(t, string(api.VMStatusStopping), *r.Status, "Expected response Status to match string(api.VMStatusStopping)")
					}
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_RefreshVm(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	cases := []struct {
		name    string
		resp    api.PutV1VmVmIdResponse
		wantErr string
	}{
		{
			name: "statuscode 202",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusRunning)),
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 207",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.VmListCommandResponse{
					{
						Name:   StrPtr(vmName),
						VmId:   StrPtr(vmId),
						Status: StrPtr(string(api.VMStatusRunning)),
					},
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			resp: api.PutV1VmVmIdResponse{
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
				GetV1VmWithResponse(mock.Anything).
				Return(&api.GetV1VmResponse{
					HTTPResponse: GetHttpResponse(200),
					JSON200: &api.ListvmResponse{
						{
							VmId: vmId,
							Name: vmName,
						},
					},
				}, nil).Once()

			mockClient.
				EXPECT().
				PutV1VmVmIdWithResponse(
					mock.Anything,
					vmId,
					mock.Anything,
				).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.RefreshVm(context.Background(), vmName)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				for _, r := range resp {
					if assert.NotNil(t, r.Name, "Name should not be nil") {
						assert.Equal(t, vmName, *r.Name, "Expected response Name to match vmName")
					}
					if assert.NotNil(t, r.VmId, "VmId should not be nil") {
						assert.Equal(t, vmId, *r.VmId, "Expected response VmId to match vmId")
					}
					if assert.NotNil(t, r.Status, "Status should not be nil") {
						assert.Equal(t, string(api.VMStatusRunning), *r.Status, "Expected response Status to match string(api.VMStatusRunning)")
					}
				}
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_TriggerCommandEmptyBodyVm_Errors(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	cases := []struct {
		name        string
		listMockErr error
		putMockErr  error
		wantErr     string
	}{
		{
			name:        "GetVmId api error",
			listMockErr: assert.AnError,
			wantErr:     "failed to list VMs: " + assert.AnError.Error(),
		},
		{
			name:       "PutV1VmVmId api error",
			putMockErr: assert.AnError,
			wantErr:    assert.AnError.Error(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			if c.listMockErr != nil {
				mockClient.
					EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(nil, c.listMockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VmWithResponse(mock.Anything).
					Return(&api.GetV1VmResponse{
						HTTPResponse: GetHttpResponse(200),
						JSON200: &api.ListvmResponse{
							{
								VmId: vmId,
								Name: vmName,
							},
						},
					}, nil).Once()

				mockClient.
					EXPECT().
					PutV1VmVmIdWithResponse(
						mock.Anything,
						vmId,
						mock.Anything,
					).
					Return(nil, c.putMockErr).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.StartVm(context.Background(), vmName)
			assert.Nil(t, resp)
			assert.EqualError(t, err, c.wantErr)
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_PollForVmState(t *testing.T) {
	vmName := testVmName
	vmId := testVmId

	// helper to build a GetV1VmResponse for GetListVms
	vmListResp := func() *api.GetV1VmResponse {
		return &api.GetV1VmResponse{
			HTTPResponse: GetHttpResponse(200),
			JSON200:      &api.ListvmResponse{{Name: vmName, VmId: vmId}},
		}
	}

	// helper to build a GetV1VmVmIdResponse with a given status
	vmInfoResp := func(status api.VMStatus) *api.GetV1VmVmIdResponse {
		return &api.GetV1VmVmIdResponse{
			HTTPResponse: GetHttpResponse(200),
			JSON200: &api.VmStatusResponse{
				Name:   vmName,
				VmId:   vmId,
				Status: status,
			},
		}
	}

	t.Run("reaches expected state after polling", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		// Poll 1: Pending -> updateMsg called
		mockClient.EXPECT().GetV1VmWithResponse(mock.Anything).Return(vmListResp(), nil).Once()
		mockClient.EXPECT().GetV1VmVmIdWithResponse(mock.Anything, vmId, mock.Anything).
			Return(vmInfoResp(api.VMStatusPending), nil).Once()
		// Poll 2: Running -> matches expected, returns nil
		mockClient.EXPECT().GetV1VmWithResponse(mock.Anything).Return(vmListResp(), nil).Once()
		mockClient.EXPECT().GetV1VmVmIdWithResponse(mock.Anything, vmId, mock.Anything).
			Return(vmInfoResp(api.VMStatusRunning), nil).Once()

		testClient := &ApiClient{Api: mockClient}

		var msgs []string
		err := testClient.PollForVmState(context.Background(), vmName, []api.VMStatus{api.VMStatusRunning}, func(msg string) {
			msgs = append(msgs, msg)
		})
		assert.NoError(t, err)
		assert.Equal(t, []string{string(api.VMStatusPending), string(api.VMStatusRunning)}, msgs)
		mockClient.AssertExpectations(t)
	})

	t.Run("reaches expected state immediately", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		mockClient.EXPECT().GetV1VmWithResponse(mock.Anything).Return(vmListResp(), nil).Once()
		mockClient.EXPECT().GetV1VmVmIdWithResponse(mock.Anything, vmId, mock.Anything).
			Return(vmInfoResp(api.VMStatusStopped), nil).Once()

		testClient := &ApiClient{Api: mockClient}

		var msgs []string
		err := testClient.PollForVmState(context.Background(), vmName, []api.VMStatus{api.VMStatusStopped, api.VMStatusRunning}, func(msg string) {
			msgs = append(msgs, msg)
		})
		assert.NoError(t, err)
		assert.Equal(t, []string{string(api.VMStatusStopped)}, msgs)
		mockClient.AssertExpectations(t)
	})

	t.Run("returns error on GetVmInfo failure", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)

		mockClient.EXPECT().GetV1VmWithResponse(mock.Anything).
			Return(nil, assert.AnError).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVmState(context.Background(), vmName, []api.VMStatus{api.VMStatusRunning}, func(msg string) {})
		assert.EqualError(t, err, "failed to list VMs: "+assert.AnError.Error())
		mockClient.AssertExpectations(t)
	})
}

func TestApiClient_ScheduleVm(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	scheduleTime := api.VmTimeParameter("in:30m")
	extendTime := api.VmTimeParameter("5m")
	cases := []struct {
		name    string
		task    api.VmTaskParameter
		time    *api.VmTimeParameter
		resp    api.PutV1VmVmIdResponse
		wantErr string
	}{
		{
			name: "start statuscode 202",
			task: api.VmTaskParameterStart,
			time: &scheduleTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusStopped)),
				},
			},
		},
		{
			name: "stop statuscode 202",
			task: api.VmTaskParameterStop,
			time: &scheduleTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusRunning)),
				},
			},
		},
		{
			name: "extend statuscode 202",
			task: api.VmTaskParameterExtend,
			time: &extendTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusRunning)),
				},
			},
		},
		{
			name: "cancel statuscode 202 no time",
			task: api.VmTaskParameterCancel,
			time: nil,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusRunning)),
				},
			},
		},
		{
			name: "statuscode 207 multi-response",
			task: api.VmTaskParameterStart,
			time: &scheduleTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.VmListCommandResponse{
					{
						Name:   StrPtr(vmName),
						VmId:   StrPtr(vmId),
						Status: StrPtr(string(api.VMStatusStopped)),
					},
				},
			},
		},
		{
			name: "statuscode 400",
			task: api.VmTaskParameterStart,
			time: &scheduleTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			task: api.VmTaskParameterStart,
			time: &scheduleTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			task: api.VmTaskParameterStart,
			time: &scheduleTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			task: api.VmTaskParameterStart,
			time: &scheduleTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			task: api.VmTaskParameterStart,
			time: &scheduleTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name: "empty list response returns error",
			task: api.VmTaskParameterStart,
			time: &scheduleTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207:      &api.VmListCommandResponse{},
			},
			wantErr: "empty response list",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.
				EXPECT().
				GetV1VmWithResponse(mock.Anything).
				Return(&api.GetV1VmResponse{
					HTTPResponse: GetHttpResponse(200),
					JSON200: &api.ListvmResponse{
						{VmId: vmId, Name: vmName},
					},
				}, nil).Once()

			mockClient.
				EXPECT().
				PutV1VmVmIdWithResponse(
					mock.Anything,
					vmId,
					mock.MatchedBy(func(p *api.PutV1VmVmIdParams) bool {
						return p.Cmd == api.VmCmdParameterSchedule &&
							p.Task != nil && *p.Task == c.task &&
							p.Time == c.time
					}),
				).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.ScheduleVm(context.Background(), vmName, c.task, c.time)
			if c.wantErr != "" {
				assert.Nil(t, resp)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, resp)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_ScheduleVm_GetVmIdError(t *testing.T) {
	vmName := testVmName
	scheduleTime := api.VmTimeParameter("in:30m")

	mockClient := apimock.NewMockClientWithResponsesInterface(t)
	mockClient.
		EXPECT().
		GetV1VmWithResponse(mock.Anything).
		Return(nil, assert.AnError).Once()

	testClient := &ApiClient{Api: mockClient}

	resp, err := testClient.ScheduleVm(context.Background(), vmName, api.VmTaskParameterStart, &scheduleTime)
	assert.Nil(t, resp)
	assert.EqualError(t, err, "failed to list VMs: "+assert.AnError.Error())
	mockClient.AssertExpectations(t)
}

func TestApiClient_ProtectVm(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	protectTime := api.VmTimeParameter("in:30m")
	cases := []struct {
		name    string
		task    api.VmTaskParameter
		time    *api.VmTimeParameter
		resp    api.PutV1VmVmIdResponse
		wantErr string
	}{
		{
			name: "enable statuscode 202 no time",
			task: api.VmTaskParameterEnable,
			time: nil,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusRunning)),
				},
			},
		},
		{
			name: "disable statuscode 202 with time",
			task: api.VmTaskParameterDisable,
			time: &protectTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusRunning)),
				},
			},
		},
		{
			name: "statuscode 207 multi-response",
			task: api.VmTaskParameterEnable,
			time: &protectTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.VmListCommandResponse{
					{
						Name:   StrPtr(vmName),
						VmId:   StrPtr(vmId),
						Status: StrPtr(string(api.VMStatusRunning)),
					},
				},
			},
		},
		{
			name: "statuscode 400",
			task: api.VmTaskParameterEnable,
			time: &protectTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			task: api.VmTaskParameterEnable,
			time: &protectTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			task: api.VmTaskParameterEnable,
			time: &protectTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 404",
			task: api.VmTaskParameterEnable,
			time: &protectTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(404),
				JSON404:      &api.ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "statuscode 500",
			task: api.VmTaskParameterEnable,
			time: &protectTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(500),
				JSON500:      &api.ErrorResponse{Message: "internal server error"},
			},
			wantErr: "internal server error",
		},
		{
			name: "empty list response returns error",
			task: api.VmTaskParameterEnable,
			time: &protectTime,
			resp: api.PutV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207:      &api.VmListCommandResponse{},
			},
			wantErr: "empty response list",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockClient := apimock.NewMockClientWithResponsesInterface(t)
			mockClient.
				EXPECT().
				GetV1VmWithResponse(mock.Anything).
				Return(&api.GetV1VmResponse{
					HTTPResponse: GetHttpResponse(200),
					JSON200: &api.ListvmResponse{
						{VmId: vmId, Name: vmName},
					},
				}, nil).Once()

			mockClient.
				EXPECT().
				PutV1VmVmIdWithResponse(
					mock.Anything,
					vmId,
					mock.MatchedBy(func(p *api.PutV1VmVmIdParams) bool {
						return p.Cmd == api.VmCmdParameterProtect &&
							p.Task != nil && *p.Task == c.task &&
							p.Time == c.time
					}),
				).
				Return(&c.resp, nil).Once()

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.ProtectVm(context.Background(), vmName, c.task, c.time)
			if c.wantErr != "" {
				assert.Nil(t, resp)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, resp)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_ProtectVm_GetVmIdError(t *testing.T) {
	vmName := testVmName
	protectTime := api.VmTimeParameter("in:30m")

	mockClient := apimock.NewMockClientWithResponsesInterface(t)
	mockClient.
		EXPECT().
		GetV1VmWithResponse(mock.Anything).
		Return(nil, assert.AnError).Once()

	testClient := &ApiClient{Api: mockClient}

	resp, err := testClient.ProtectVm(context.Background(), vmName, api.VmTaskParameterEnable, &protectTime)
	assert.Nil(t, resp)
	assert.EqualError(t, err, "failed to list VMs: "+assert.AnError.Error())
	mockClient.AssertExpectations(t)
}

func TestApiClient_BulkDeleteVm(t *testing.T) {
	vmIds := []string{testVmId, "i-1234567890abcdef1", "i-1234567890abcdef2"}
	force := BoolPtr(false)
	deleteEBS := BoolPtr(true)
	deleteSG := BoolPtr(false)

	cases := []struct {
		name    string
		resp    api.DeleteV1VmResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 207",
			resp: api.DeleteV1VmResponse{
				HTTPResponse: GetHttpResponse(207),
				JSON207: &api.DeleteVMListResponse{
					Deleted: vmIds,
					Failed:  nil,
				},
			},
			wantErr: "",
		},
		{
			name: "statuscode 400",
			resp: api.DeleteV1VmResponse{
				HTTPResponse: GetHttpResponse(400),
				JSON400:      &api.ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "statuscode 401",
			resp: api.DeleteV1VmResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.DeleteV1VmResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 500",
			resp: api.DeleteV1VmResponse{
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
			if c.mockErr != nil {
				mockClient.EXPECT().
					DeleteV1VmWithResponse(mock.Anything, mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.EXPECT().
					DeleteV1VmWithResponse(mock.Anything, mock.MatchedBy(func(body api.DeleteV1VmJSONRequestBody) bool {
						return assert.Equal(t, vmIds, body.VmIds) &&
							assert.Equal(t, force, body.Force) &&
							assert.Equal(t, deleteEBS, body.DeleteEBS) &&
							assert.Equal(t, deleteSG, body.DeleteSecurityGroups)
					})).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			resp, err := testClient.BulkDeleteVm(context.Background(), vmIds, force, deleteEBS, deleteSG)
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, vmIds, resp.Deleted)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestApiClient_StartVm_NilCommandResponsePanics(t *testing.T) {
	vmName := testVmName
	vmId := testVmId

	mockClient := apimock.NewMockClientWithResponsesInterface(t)
	mockClient.EXPECT().
		GetV1VmWithResponse(mock.Anything).
		Return(&api.GetV1VmResponse{
			HTTPResponse: GetHttpResponse(200),
			JSON200: &api.ListvmResponse{{
				VmId: vmId,
				Name: vmName,
			}},
		}, nil).Once()
	mockClient.EXPECT().
		PutV1VmVmIdWithResponse(mock.Anything, vmId, mock.Anything).
		Return(&api.PutV1VmVmIdResponse{
			HTTPResponse: GetHttpResponse(202),
			JSON202:      nil,
		}, nil).Once()

	testClient := &ApiClient{Api: mockClient}

	assert.Panics(t, func() {
		_, _ = testClient.StartVm(context.Background(), vmName)
	})
	mockClient.AssertExpectations(t)
}

func TestApiClient_CreateVm(t *testing.T) {
	vmBody := api.PostV1VmJSONRequestBody{}
	wantResp := &api.CreateVMObjectResponse{}

	t.Run("success", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		mockClient.EXPECT().
			PostV1VmWithResponse(mock.Anything, vmBody, mock.Anything).
			Return(&api.PostV1VmResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202:      wantResp,
			}, nil).Once()

		testClient := &ApiClient{Api: mockClient}

		resp, err := testClient.CreateVm(context.Background(), vmBody)
		assert.NoError(t, err)
		assert.Equal(t, wantResp, resp)
		mockClient.AssertExpectations(t)
	})

	t.Run("api error", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		mockClient.EXPECT().
			PostV1VmWithResponse(mock.Anything, vmBody, mock.Anything).
			Return(nil, assert.AnError).Once()

		testClient := &ApiClient{Api: mockClient}

		resp, err := testClient.CreateVm(context.Background(), vmBody)
		assert.Nil(t, resp)
		assert.EqualError(t, err, assert.AnError.Error())
		mockClient.AssertExpectations(t)
	})
}

func TestApiClient_PollForVmState_ProvisioningThenRunning(t *testing.T) {
	vmName := testVmName
	vmId := testVmId

	mockClient := apimock.NewMockClientWithResponsesInterface(t)
	mockClient.EXPECT().
		GetV1VmWithResponse(mock.Anything).
		Return(&api.GetV1VmResponse{
			HTTPResponse: GetHttpResponse(200),
			JSON200:      &api.ListvmResponse{},
		}, nil).Once()
	mockClient.EXPECT().
		GetV1VmWithResponse(mock.Anything).
		Return(&api.GetV1VmResponse{
			HTTPResponse: GetHttpResponse(200),
			JSON200: &api.ListvmResponse{{
				Name: vmName,
				VmId: vmId,
			}},
		}, nil).Once()
	mockClient.EXPECT().
		GetV1VmVmIdWithResponse(mock.Anything, vmId, mock.Anything).
		Return(&api.GetV1VmVmIdResponse{
			HTTPResponse: GetHttpResponse(200),
			JSON200: &api.VmStatusResponse{
				Name:   vmName,
				VmId:   vmId,
				Status: api.VMStatusRunning,
			},
		}, nil).Once()

	testClient := &ApiClient{Api: mockClient}

	var msgs []string
	err := testClient.PollForVmState(context.Background(), vmName, []api.VMStatus{api.VMStatusRunning}, func(msg string) {
		msgs = append(msgs, msg)
	})
	assert.NoError(t, err)
	assert.Equal(t, []string{"provisioning", string(api.VMStatusRunning)}, msgs)
	mockClient.AssertExpectations(t)
}

func TestApiClient_DeleteVmById(t *testing.T) {
	vmName := testVmName
	vmId := testVmId
	force := BoolPtr(true)

	t.Run("success", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		mockClient.EXPECT().
			GetV1VmWithResponse(mock.Anything).
			Return(&api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListvmResponse{{
					VmId: vmId,
					Name: vmName,
				}},
			}, nil).Once()
		mockClient.EXPECT().
			DeleteV1VmVmIdWithResponse(mock.Anything, vmId, mock.MatchedBy(func(params *api.DeleteV1VmVmIdParams) bool {
				return assert.Equal(t, force, params.Force)
			})).
			Return(&api.DeleteV1VmVmIdResponse{
				HTTPResponse: GetHttpResponse(202),
				JSON202: &api.VmCommandResponse{
					Name:   StrPtr(vmName),
					VmId:   StrPtr(vmId),
					Status: StrPtr(string(api.VMStatusStopping)),
				},
			}, nil).Once()

		testClient := &ApiClient{Api: mockClient}

		resp, err := testClient.DeleteVmById(context.Background(), vmName, force)
		assert.NoError(t, err)
		if assert.NotNil(t, resp) {
			assert.Equal(t, vmName, *resp.Name)
			assert.Equal(t, vmId, *resp.VmId)
		}
		mockClient.AssertExpectations(t)
	})

	t.Run("get vm id error", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		mockClient.EXPECT().
			GetV1VmWithResponse(mock.Anything).
			Return(nil, assert.AnError).Once()

		testClient := &ApiClient{Api: mockClient}

		resp, err := testClient.DeleteVmById(context.Background(), vmName, force)
		assert.Nil(t, resp)
		assert.EqualError(t, err, "failed to list VMs: "+assert.AnError.Error())
		mockClient.AssertExpectations(t)
	})

	t.Run("delete api error", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		mockClient.EXPECT().
			GetV1VmWithResponse(mock.Anything).
			Return(&api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListvmResponse{{
					VmId: vmId,
					Name: vmName,
				}},
			}, nil).Once()
		mockClient.EXPECT().
			DeleteV1VmVmIdWithResponse(mock.Anything, vmId, mock.Anything).
			Return(nil, assert.AnError).Once()

		testClient := &ApiClient{Api: mockClient}

		resp, err := testClient.DeleteVmById(context.Background(), vmName, force)
		assert.Nil(t, resp)
		assert.EqualError(t, err, assert.AnError.Error())
		mockClient.AssertExpectations(t)
	})
}

func TestApiClient_PollForVmDisappeared(t *testing.T) {
	vmName := testVmName
	vmId := testVmId

	t.Run("returns when vm disappears", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		mockClient.EXPECT().
			GetV1VmWithResponse(mock.Anything).
			Return(&api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200: &api.ListvmResponse{{
					Name: vmName,
					VmId: vmId,
				}},
			}, nil).Once()
		mockClient.EXPECT().
			GetV1VmWithResponse(mock.Anything).
			Return(&api.GetV1VmResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.ListvmResponse{},
			}, nil).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVmDisappeared(context.Background(), vmName)
		assert.NoError(t, err)
		mockClient.AssertExpectations(t)
	})

	t.Run("returns error when list fails", func(t *testing.T) {
		mockClient := apimock.NewMockClientWithResponsesInterface(t)
		mockClient.EXPECT().
			GetV1VmWithResponse(mock.Anything).
			Return(nil, assert.AnError).Once()

		testClient := &ApiClient{Api: mockClient}

		err := testClient.PollForVmDisappeared(context.Background(), vmName)
		assert.EqualError(t, err, assert.AnError.Error())
		mockClient.AssertExpectations(t)
	})
}
