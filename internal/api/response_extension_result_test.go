/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func httpResp(statusCode int) *http.Response {
	rec := httptest.NewRecorder()
	rec.WriteHeader(statusCode)
	return rec.Result()
}

func TestGetHealthcheckResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetHealthcheckResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetHealthcheckResponse{
				HTTPResponse: httpResp(200),
				JSON200:      &HealthCheckResponse{},
			},
		},
		{
			name: "503 with error message",
			resp: GetHealthcheckResponse{
				HTTPResponse: httpResp(503),
				JSON503:      &HealthCheckResponse{Error: stringPtr("db down")},
			},
			wantErr: "db down",
		},
		{
			name: "503 without error message",
			resp: GetHealthcheckResponse{
				HTTPResponse: httpResp(503),
				JSON503:      &HealthCheckResponse{},
			},
			wantErr: "service unavailable",
		},
		{
			name: "unexpected status",
			resp: GetHealthcheckResponse{
				HTTPResponse: httpResp(418),
			},
			wantErr: "unexpected status code: 418",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, err := c.resp.Result()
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

func TestGetV1VersioninfoResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VersioninfoResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VersioninfoResponse{
				HTTPResponse: httpResp(200),
				JSON200:      &VersionInfoResponse{},
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1VersioninfoResponse{
				HTTPResponse: httpResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "500 server error",
			resp: GetV1VersioninfoResponse{
				HTTPResponse: httpResp(500),
				JSON500:      &ErrorResponse{Message: "internal error"},
			},
			wantErr: "internal error",
		},
		{
			name: "unexpected status",
			resp: GetV1VersioninfoResponse{
				HTTPResponse: httpResp(418),
			},
			wantErr: "unexpected status code: 418",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, err := c.resp.Result()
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

func TestDeleteV1SecretResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    DeleteV1SecretResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: DeleteV1SecretResponse{HTTPResponse: httpResp(200)},
		},
		{
			name: "204 No Content",
			resp: DeleteV1SecretResponse{HTTPResponse: httpResp(204)},
		},
		{
			name: "400 bad request",
			resp: DeleteV1SecretResponse{
				HTTPResponse: httpResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: DeleteV1SecretResponse{
				HTTPResponse: httpResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 forbidden with message",
			resp: DeleteV1SecretResponse{
				HTTPResponse: httpResp(403),
				JSON403:      &ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "403 forbidden with middleware detail",
			resp: DeleteV1SecretResponse{
				HTTPResponse: httpResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"middleware denied"}`),
			},
			wantErr: "middleware denied",
		},
		{
			name: "404 not found",
			resp: DeleteV1SecretResponse{
				HTTPResponse: httpResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: DeleteV1SecretResponse{
				HTTPResponse: httpResp(500),
				JSON500:      &ErrorResponse{Message: "internal error"},
			},
			wantErr: "internal error",
		},
		{
			name:    "unexpected status",
			resp:    DeleteV1SecretResponse{HTTPResponse: httpResp(418)},
			wantErr: "unexpected status code: 418",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.resp.Result()
			if c.wantErr != "" {
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetV1VecuVecuIdOrNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VecuVecuIdOrNameResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: httpResp(200),
				JSON200:      &VECUStatusResponse{DisplayName: "test-vecu", VecuId: "id-123"},
			},
		},
		{
			name: "400 bad request",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: httpResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: httpResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 with middleware detail",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: httpResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"access denied"}`),
			},
			wantErr: "access denied",
		},
		{
			name: "404 not found",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: httpResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: httpResp(500),
				JSON500:      &ErrorResponse{Message: "internal error"},
			},
			wantErr: "internal error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VecuVecuIdOrNameResponse{HTTPResponse: httpResp(418)},
			wantErr: "unexpected status code: 418",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, err := c.resp.Result()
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

func TestPostV1VecuResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PostV1VecuResponse
		wantErr string
	}{
		{
			name: "202 accepted",
			resp: PostV1VecuResponse{
				HTTPResponse: httpResp(202),
				JSON202:      &CreateVECUObjectResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: PostV1VecuResponse{
				HTTPResponse: httpResp(400),
				JSON400:      &ErrorResponse{Message: "invalid name"},
			},
			wantErr: "invalid name",
		},
		{
			name: "404 not found",
			resp: PostV1VecuResponse{
				HTTPResponse: httpResp(404),
				JSON404:      &ErrorResponse{Message: "config not found"},
			},
			wantErr: "config not found",
		},
		{
			name:    "unexpected status",
			resp:    PostV1VecuResponse{HTTPResponse: httpResp(418)},
			wantErr: "unexpected status code: 418",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, err := c.resp.Result()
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

func TestGetV1VmResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VmResponse
		sorted  bool
		wantErr string
		wantLen int
	}{
		{
			name: "200 OK unsorted",
			resp: GetV1VmResponse{
				HTTPResponse: httpResp(200),
				JSON200:      &ListvmResponse{{Name: "b-vm"}, {Name: "a-vm"}},
			},
			sorted:  false,
			wantLen: 2,
		},
		{
			name: "200 OK sorted",
			resp: GetV1VmResponse{
				HTTPResponse: httpResp(200),
				JSON200:      &ListvmResponse{{Name: "b-vm"}, {Name: "a-vm"}},
			},
			sorted:  true,
			wantLen: 2,
		},
		{
			name: "401 unauthorized",
			resp: GetV1VmResponse{
				HTTPResponse: httpResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VmResponse{HTTPResponse: httpResp(418)},
			wantErr: "unexpected status code: 418",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, err := c.resp.Result(c.sorted)
			if c.wantErr != "" {
				assert.Nil(t, result)
				assert.EqualError(t, err, c.wantErr)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Len(t, *result, c.wantLen)
				if c.sorted {
					assert.Equal(t, "a-vm", (*result)[0].Name)
				}
			}
		})
	}
}

func TestVmUploadConfigResponse_String(t *testing.T) {
	cases := []struct {
		name               string
		instanceType       *string
		releaseDate        *interface{}
		wantInstanceType   string
		wantReleaseDateStr string
	}{
		{
			name:             "with instance type",
			instanceType:     stringPtr("t3.large"),
			wantInstanceType: "t3.large",
		},
		{
			name:             "without instance type",
			instanceType:     nil,
			wantInstanceType: "N/A",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := VmUploadConfigResponse{
				Configuration: VmConfigurationInstance{
					ConfigName: "test-config",
					Quota:      5,
					Version: VmConfigurationVersion{
						Version:      "1.0.0",
						InstanceType: c.instanceType,
						Description:  "Test VM config",
					},
				},
				Message: "success",
			}
			str := resp.String()
			assert.Contains(t, str, "test-config")
			assert.Contains(t, str, "1.0.0")
			assert.Contains(t, str, c.wantInstanceType)
			assert.Contains(t, str, "success")
		})
	}
}

func TestParseMiddlewareResponse(t *testing.T) {
	cases := []struct {
		name    string
		body    []byte
		wantErr bool
		want    string
	}{
		{
			name: "valid JSON",
			body: []byte(`{"detail":"access denied"}`),
			want: "access denied",
		},
		{
			name:    "invalid JSON",
			body:    []byte(`{invalid`),
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, err := parseMiddlewareResponse(c.body)
			if c.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.want, result.Detail)
			}
		})
	}
}
