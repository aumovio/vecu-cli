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

func TestApiClient_GetKubeClientConfig(t *testing.T) {
	cases := []struct {
		name    string
		resp    api.GetV1VecuAccessTokenResponse
		mockErr error
		wantErr string
	}{
		{
			name: "statuscode 200",
			resp: api.GetV1VecuAccessTokenResponse{
				HTTPResponse: GetHttpResponse(200),
				JSON200:      &api.AccessTokenResponse{},
			},
			wantErr: "",
		},
		{
			name: "statuscode 401",
			resp: api.GetV1VecuAccessTokenResponse{
				HTTPResponse: GetHttpResponse(401),
				JSON401:      &api.ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "statuscode 403",
			resp: api.GetV1VecuAccessTokenResponse{
				HTTPResponse: GetHttpResponse(403),
				JSON403:      &api.ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "statuscode 500",
			resp: api.GetV1VecuAccessTokenResponse{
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
			resp: api.GetV1VecuAccessTokenResponse{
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
					GetV1VecuAccessTokenWithResponse(mock.Anything).
					Return(nil, c.mockErr).Once()
			} else {
				mockClient.
					EXPECT().
					GetV1VecuAccessTokenWithResponse(mock.Anything).
					Return(&c.resp, nil).Once()
			}

			testClient := &ApiClient{Api: mockClient}

			result, err := testClient.GetKubeClientConfig(context.Background())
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
			}
			mockClient.AssertExpectations(t)
		})
	}
}
