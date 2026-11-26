/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeHTTPResp(statusCode int) *http.Response {
	rec := httptest.NewRecorder()
	rec.WriteHeader(statusCode)
	return rec.Result()
}

func TestUploadConfigResponse_String(t *testing.T) {
	cases := []struct {
		name               string
		releaseDate        *time.Time
		wantReleaseDateStr string
	}{
		{
			name: "with release date",
			releaseDate: func() *time.Time {
				releaseDate := time.Date(2006, 6, 2, 0, 0, 0, 0, time.UTC)
				return &releaseDate
			}(),
			wantReleaseDateStr: "2006-06-02",
		},
		{
			name:               "without release date",
			releaseDate:        nil,
			wantReleaseDateStr: "N/A",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actualStr := UploadConfigResponse{
				Configuration: ConfigurationInstance{
					ConfigName:   "TestConfig",
					InstanceType: "vecu",
					Version: ConfigurationVersion{
						Version:     "1.0.0",
						ReleaseDate: c.releaseDate,
						Description: "Test configuration version",
					},
				},
			}.String()
			expectedStr := fmt.Sprintf(`Created vECU Configuration
--------------------------
NAME:         TestConfig
TYPE:         vecu
VERSION:      1.0.0
RELEASE_DATE: %s
DESCRIPTION:  Test configuration version
`,
				c.wantReleaseDateStr,
			)
			assert.Equal(t, expectedStr, actualStr)
		})
	}
}

func TestVmUploadConfigResponse_String_Extended(t *testing.T) {
	cases := []struct {
		name             string
		instanceType     *string
		releaseDate      *time.Time
		wantInstanceType string
		wantReleaseDate  string
	}{
		{
			name:         "with all fields",
			instanceType: stringPtr("t3.large"),
			releaseDate: func() *time.Time {
				d := time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC)
				return &d
			}(),
			wantInstanceType: "t3.large",
			wantReleaseDate:  "2025-03-15",
		},
		{
			name:             "without instance type and release date",
			instanceType:     nil,
			releaseDate:      nil,
			wantInstanceType: "N/A",
			wantReleaseDate:  "N/A",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := VmUploadConfigResponse{
				Configuration: VmConfigurationInstance{
					ConfigName: "vm-config",
					Quota:      5,
					Version: VmConfigurationVersion{
						Version:      "2.0.0",
						InstanceType: c.instanceType,
						ReleaseDate:  c.releaseDate,
						Description:  "VM config desc",
					},
				},
				Message: "created",
			}
			str := resp.String()
			assert.Contains(t, str, "vm-config")
			assert.Contains(t, str, "2.0.0")
			assert.Contains(t, str, c.wantInstanceType)
			assert.Contains(t, str, c.wantReleaseDate)
			assert.Contains(t, str, "VM config desc")
			assert.Contains(t, str, "5")
			assert.Contains(t, str, "created")
		})
	}
}

func TestParseMiddlewareResponse_Extended(t *testing.T) {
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

func TestGetHealthcheckResponse_Result_Extended(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetHealthcheckResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetHealthcheckResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &HealthCheckResponse{},
			},
		},
		{
			name: "503 with error message",
			resp: GetHealthcheckResponse{
				HTTPResponse: makeHTTPResp(503),
				JSON503:      &HealthCheckResponse{Error: stringPtr("db down")},
			},
			wantErr: "db down",
		},
		{
			name: "503 without error message",
			resp: GetHealthcheckResponse{
				HTTPResponse: makeHTTPResp(503),
				JSON503:      &HealthCheckResponse{},
			},
			wantErr: "service unavailable",
		},
		{
			name:    "unexpected status",
			resp:    GetHealthcheckResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1ServiceinfoResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1ServiceinfoResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ServiceInfoResponse{},
			},
		},
		{
			name: "200 nil body",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(200),
			},
			wantErr: "empty response for status 200",
		},
		{
			name: "401 with message",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "401 nil body",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(401),
			},
			wantErr: "401 Unauthorized",
		},
		{
			name: "403 with message",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "403 middleware detail",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"middleware denied"}`),
			},
			wantErr: "middleware denied",
		},
		{
			name: "403 nil body",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(403),
			},
			wantErr: "403 Forbidden",
		},
		{
			name: "404 with message",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "404 nil body",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(404),
			},
			wantErr: "404 Not Found",
		},
		{
			name: "500 with message",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name: "500 nil body",
			resp: GetV1ServiceinfoResponse{
				HTTPResponse: makeHTTPResp(500),
			},
			wantErr: "500 Internal Server Error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1ServiceinfoResponse{HTTPResponse: makeHTTPResp(418)},
			wantErr: "unexpected status code: 418 I'm a teapot",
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

func TestDeleteV1VecuResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    DeleteV1VecuResponse
		wantErr string
	}{
		{
			name: "207 multi-status",
			resp: DeleteV1VecuResponse{
				HTTPResponse: makeHTTPResp(207),
				JSON207:      &DeleteListResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: DeleteV1VecuResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: DeleteV1VecuResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 with message",
			resp: DeleteV1VecuResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "403 middleware detail",
			resp: DeleteV1VecuResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"middleware error"}`),
			},
			wantErr: "middleware error",
		},
		{
			name: "500 server error",
			resp: DeleteV1VecuResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "internal error"},
			},
			wantErr: "internal error",
		},
		{
			name:    "unexpected status",
			resp:    DeleteV1VecuResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VecuResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VecuResponse
		sorted  bool
		wantErr string
		wantLen int
	}{
		{
			name: "200 unsorted",
			resp: GetV1VecuResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ListVECUResponse{{DisplayName: "z-vecu"}, {DisplayName: "a-vecu"}},
			},
			sorted:  false,
			wantLen: 2,
		},
		{
			name: "200 sorted",
			resp: GetV1VecuResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ListVECUResponse{{DisplayName: "z-vecu"}, {DisplayName: "a-vecu"}},
			},
			sorted:  true,
			wantLen: 2,
		},
		{
			name: "400 bad request",
			resp: GetV1VecuResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: GetV1VecuResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 with message",
			resp: GetV1VecuResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VecuResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw error"}`),
			},
			wantErr: "mw error",
		},
		{
			name: "404 not found",
			resp: GetV1VecuResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: GetV1VecuResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VecuResponse{HTTPResponse: makeHTTPResp(418)},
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
					assert.Equal(t, "a-vecu", (*result)[0].DisplayName)
				}
			}
		})
	}
}

func TestPostV1VecuResponse_Result_Extended(t *testing.T) {
	cases := []struct {
		name    string
		resp    PostV1VecuResponse
		wantErr string
	}{
		{
			name: "202 accepted",
			resp: PostV1VecuResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202:      &CreateVECUObjectResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: PostV1VecuResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "invalid name"},
			},
			wantErr: "invalid name",
		},
		{
			name: "401 unauthorized",
			resp: PostV1VecuResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 with message",
			resp: PostV1VecuResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "403 middleware detail",
			resp: PostV1VecuResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: PostV1VecuResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "config not found"},
			},
			wantErr: "config not found",
		},
		{
			name: "500 server error",
			resp: PostV1VecuResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PostV1VecuResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VecuAccessTokenResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VecuAccessTokenResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VecuAccessTokenResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &AccessTokenResponse{},
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1VecuAccessTokenResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 with message",
			resp: GetV1VecuAccessTokenResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VecuAccessTokenResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "500 server error",
			resp: GetV1VecuAccessTokenResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VecuAccessTokenResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VecuConfigResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VecuConfigResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ListVECUConfigResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: GetV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: GetV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: GetV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: GetV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VecuConfigResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPostV1VecuConfigResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PostV1VecuConfigResponse
		wantErr string
	}{
		{
			name: "201 created",
			resp: PostV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(201),
				JSON201:      &UploadConfigResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: PostV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: PostV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: PostV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: PostV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: PostV1VecuConfigResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PostV1VecuConfigResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestDeleteV1VecuConfigConfigNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    DeleteV1VecuConfigConfigNameResponse
		wantErr string
	}{
		{
			name: "207 multi-status",
			resp: DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(207),
				JSON207:      &DeleteConfigResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: DeleteV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    DeleteV1VecuConfigConfigNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VecuConfigConfigNameResponse_Result(t *testing.T) {
	file := openapi_types.File{}
	cases := []struct {
		name    string
		resp    GetV1VecuConfigConfigNameResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(200),
				YAML200:      &file,
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: GetV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: GetV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VecuConfigConfigNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPutV1VecuConfigConfigNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PutV1VecuConfigConfigNameResponse
		wantErr string
		wantNil bool
	}{
		{
			name: "200 OK",
			resp: PutV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200: &struct {
					ConfigName *ConfigName             `json:"configName,omitempty"`
					Versions   *[]ConfigurationVersion `json:"versions,omitempty"`
				}{},
			},
		},
		{
			name: "401 unauthorized",
			resp: PutV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: PutV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: PutV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: PutV1VecuConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PutV1VecuConfigConfigNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPutV1QuotaConfigNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PutV1QuotaConfigNameResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: PutV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &PutQuotaResponse{},
			},
		},
		{
			name: "401 unauthorized",
			resp: PutV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: PutV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: PutV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: PutV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PutV1QuotaConfigNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1QuotaConfigNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1QuotaConfigNameResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &GetQuotaResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: GetV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: GetV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: GetV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: GetV1QuotaConfigNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1QuotaConfigNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1QuotaResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1QuotaResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1QuotaResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ListGetQuotasResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: GetV1QuotaResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: GetV1QuotaResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1QuotaResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: GetV1QuotaResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: GetV1QuotaResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1QuotaResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VecuQuotaResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VecuQuotaResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VecuQuotaResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &QuotaResponse{},
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1VecuQuotaResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VecuQuotaResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "500 server error",
			resp: GetV1VecuQuotaResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VecuQuotaResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestDeleteV1VecuVecuIdOrNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    DeleteV1VecuVecuIdOrNameResponse
		wantErr string
	}{
		{
			name: "202 accepted",
			resp: DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202:      &CommandResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: DeleteV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    DeleteV1VecuVecuIdOrNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VecuVecuIdOrNameResponse_Result_Extended(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VecuVecuIdOrNameResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &VECUStatusResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: GetV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VecuVecuIdOrNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPutV1VecuVecuIdOrNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PutV1VecuVecuIdOrNameResponse
		wantErr string
	}{
		{
			name: "202 accepted",
			resp: PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202:      &VecuCommandResponse{},
			},
		},
		{
			name: "207 multi-status",
			resp: PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(207),
				JSON207:      &ListCommandResponse{{}},
			},
		},
		{
			name: "400 bad request",
			resp: PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: PutV1VecuVecuIdOrNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PutV1VecuVecuIdOrNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPutV1VecuVecuIdOrNamePartitionResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PutV1VecuVecuIdOrNamePartitionResponse
		wantErr string
	}{
		{
			name: "202 accepted",
			resp: PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202:      &CommandResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: PutV1VecuVecuIdOrNamePartitionResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PutV1VecuVecuIdOrNamePartitionResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestDeleteV1SecretResponse_Result_Extended(t *testing.T) {
	cases := []struct {
		name    string
		resp    DeleteV1SecretResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: DeleteV1SecretResponse{HTTPResponse: makeHTTPResp(200)},
		},
		{
			name: "204 no content",
			resp: DeleteV1SecretResponse{HTTPResponse: makeHTTPResp(204)},
		},
		{
			name: "400 bad request",
			resp: DeleteV1SecretResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: DeleteV1SecretResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: DeleteV1SecretResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: DeleteV1SecretResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: DeleteV1SecretResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    DeleteV1SecretResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1SecretResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1SecretResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1SecretResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ListSecretResponse{},
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1SecretResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1SecretResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "500 server error",
			resp: GetV1SecretResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1SecretResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPostV1SecretResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PostV1SecretResponse
		wantErr string
	}{
		{
			name: "201 created",
			resp: PostV1SecretResponse{
				HTTPResponse: makeHTTPResp(201),
				JSON201:      &CreateSecretResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: PostV1SecretResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: PostV1SecretResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: PostV1SecretResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "409 conflict",
			resp: PostV1SecretResponse{
				HTTPResponse: makeHTTPResp(409),
				JSON409:      &ErrorResponse{Message: "already exists"},
			},
			wantErr: "already exists",
		},
		{
			name: "500 server error",
			resp: PostV1SecretResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PostV1SecretResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPutV1SecretResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PutV1SecretResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: PutV1SecretResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &UpdateSecretResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: PutV1SecretResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: PutV1SecretResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: PutV1SecretResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: PutV1SecretResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: PutV1SecretResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PutV1SecretResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1WhoamiResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1WhoamiResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1WhoamiResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &WhoAmIResponse{},
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1WhoamiResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1WhoamiResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "500 server error",
			resp: GetV1WhoamiResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1WhoamiResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VmResponse_Result_Extended(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VmResponse
		sorted  bool
		wantErr string
		wantLen int
	}{
		{
			name: "200 unsorted",
			resp: GetV1VmResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ListvmResponse{{Name: "z-vm"}, {Name: "a-vm"}},
			},
			sorted:  false,
			wantLen: 2,
		},
		{
			name: "200 sorted",
			resp: GetV1VmResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ListvmResponse{{Name: "z-vm"}, {Name: "a-vm"}},
			},
			sorted:  true,
			wantLen: 2,
		},
		{
			name: "400 bad request",
			resp: GetV1VmResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: GetV1VmResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VmResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "500 server error",
			resp: GetV1VmResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VmResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VmConfigResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VmConfigResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VmConfigResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ListVMConfigResponse{},
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1VmConfigResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VmConfigResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "500 server error",
			resp: GetV1VmConfigResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VmConfigResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VmConfigResourcesResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VmConfigResourcesResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VmConfigResourcesResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &ListVMConfigResourcesResponse{},
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1VmConfigResourcesResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VmConfigResourcesResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "500 server error",
			resp: GetV1VmConfigResourcesResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VmConfigResourcesResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VmConfigConfigNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VmConfigConfigNameResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &VMConfiguration{},
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: GetV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: GetV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VmConfigConfigNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestDeleteV1VmConfigConfigNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    DeleteV1VmConfigConfigNameResponse
		wantErr string
	}{
		{
			name: "202 accepted with data",
			resp: DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202: &struct {
					ConfigName *string   `json:"configName,omitempty"`
					Message    *string   `json:"message,omitempty"`
					Status     *string   `json:"status,omitempty"`
					Versions   *[]string `json:"versions,omitempty"`
				}{
					ConfigName: stringPtr("my-config"),
					Message:    stringPtr("deleted"),
					Status:     stringPtr("accepted"),
					Versions:   &[]string{"v1", "v2"},
				},
			},
		},
		{
			name: "202 nil body",
			resp: DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202:      nil,
			},
			wantErr: "unexpected empty response for status 202",
		},
		{
			name: "207 multi-status",
			resp: DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(207),
				JSON207:      &DeleteConfigResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "409 conflict",
			resp: DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(409),
				JSON409:      &ErrorResponse{Message: "conflict"},
			},
			wantErr: "conflict",
		},
		{
			name: "500 server error",
			resp: DeleteV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    DeleteV1VmConfigConfigNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestDeleteV1VmConfigConfigNameVersionResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    DeleteV1VmConfigConfigNameVersionResponse
		wantErr string
	}{
		{
			name: "202 accepted with data",
			resp: DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202: &struct {
					ConfigName *string `json:"configName,omitempty"`
					Message    *string `json:"message,omitempty"`
					Status     *string `json:"status,omitempty"`
					Version    *string `json:"version,omitempty"`
				}{
					ConfigName: stringPtr("my-config"),
					Message:    stringPtr("deleted"),
					Status:     stringPtr("accepted"),
					Version:    stringPtr("v1"),
				},
			},
		},
		{
			name: "202 nil body",
			resp: DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202:      nil,
			},
			wantErr: "unexpected empty response for status 202",
		},
		{
			name: "400 bad request",
			resp: DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "409 conflict",
			resp: DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: makeHTTPResp(409),
				JSON409:      &ErrorResponse{Message: "conflict"},
			},
			wantErr: "conflict",
		},
		{
			name: "500 server error",
			resp: DeleteV1VmConfigConfigNameVersionResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    DeleteV1VmConfigConfigNameVersionResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestGetV1VmVmIdResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VmVmIdResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &VmStatusResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: GetV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: GetV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: GetV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: GetV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: GetV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VmVmIdResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPostV1VmResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PostV1VmResponse
		wantErr string
	}{
		{
			name: "202 accepted",
			resp: PostV1VmResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202:      &CreateVMObjectResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: PostV1VmResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: PostV1VmResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: PostV1VmResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: PostV1VmResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: PostV1VmResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PostV1VmResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPostV1VmConfigConfigNameResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PostV1VmConfigConfigNameResponse
		wantErr string
	}{
		{
			name: "201 created",
			resp: PostV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(201),
				JSON201:      &VmUploadConfigResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: PostV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "500 server error",
			resp: PostV1VmConfigConfigNameResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PostV1VmConfigConfigNameResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestPutV1VmVmIdResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    PutV1VmVmIdResponse
		wantErr string
	}{
		{
			name: "202 accepted",
			resp: PutV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202:      &VmCommandResponse{},
			},
		},
		{
			name: "207 with data",
			resp: PutV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(207),
				JSON207:      &VmListCommandResponse{{}},
			},
		},
		{
			name: "207 empty list",
			resp: PutV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(207),
				JSON207:      &VmListCommandResponse{},
			},
			wantErr: "empty response list",
		},
		{
			name: "207 nil body",
			resp: PutV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(207),
				JSON207:      nil,
			},
		},
		{
			name: "400 bad request",
			resp: PutV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: PutV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 forbidden",
			resp: PutV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: "forbidden"},
			},
			wantErr: "forbidden",
		},
		{
			name: "404 not found",
			resp: PutV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "500 server error",
			resp: PutV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    PutV1VmVmIdResponse{HTTPResponse: makeHTTPResp(418)},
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
			}
		})
	}
}

func TestGetV1VersioninfoResponse_Result_Extended(t *testing.T) {
	cases := []struct {
		name    string
		resp    GetV1VersioninfoResponse
		wantErr string
	}{
		{
			name: "200 OK",
			resp: GetV1VersioninfoResponse{
				HTTPResponse: makeHTTPResp(200),
				JSON200:      &VersionInfoResponse{},
			},
		},
		{
			name: "401 unauthorized",
			resp: GetV1VersioninfoResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "500 server error",
			resp: GetV1VersioninfoResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    GetV1VersioninfoResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestDeleteV1VmResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    DeleteV1VmResponse
		wantErr string
	}{
		{
			name: "207 multi-status",
			resp: DeleteV1VmResponse{
				HTTPResponse: makeHTTPResp(207),
				JSON207:      &DeleteVMListResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: DeleteV1VmResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: DeleteV1VmResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: DeleteV1VmResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "500 server error",
			resp: DeleteV1VmResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    DeleteV1VmResponse{HTTPResponse: makeHTTPResp(418)},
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

func TestDeleteV1VmVmIdResponse_Result(t *testing.T) {
	cases := []struct {
		name    string
		resp    DeleteV1VmVmIdResponse
		wantErr string
	}{
		{
			name: "202 accepted",
			resp: DeleteV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(202),
				JSON202:      &VmCommandResponse{},
			},
		},
		{
			name: "400 bad request",
			resp: DeleteV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(400),
				JSON400:      &ErrorResponse{Message: "bad request"},
			},
			wantErr: "bad request",
		},
		{
			name: "401 unauthorized",
			resp: DeleteV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(401),
				JSON401:      &ErrorResponse{Message: "unauthorized"},
			},
			wantErr: "unauthorized",
		},
		{
			name: "403 middleware detail",
			resp: DeleteV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(403),
				JSON403:      &ErrorResponse{Message: ""},
				Body:         []byte(`{"detail":"mw denied"}`),
			},
			wantErr: "mw denied",
		},
		{
			name: "404 not found",
			resp: DeleteV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(404),
				JSON404:      &ErrorResponse{Message: "not found"},
			},
			wantErr: "not found",
		},
		{
			name: "409 conflict",
			resp: DeleteV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(409),
				JSON409:      &ErrorResponse{Message: "conflict"},
			},
			wantErr: "conflict",
		},
		{
			name: "500 server error",
			resp: DeleteV1VmVmIdResponse{
				HTTPResponse: makeHTTPResp(500),
				JSON500:      &ErrorResponse{Message: "server error"},
			},
			wantErr: "server error",
		},
		{
			name:    "unexpected status",
			resp:    DeleteV1VmVmIdResponse{HTTPResponse: makeHTTPResp(418)},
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
