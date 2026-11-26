/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

type DetailMessage struct {
	Detail string `json:"detail"`
}

type VMConfigDeleteAcceptedResponse struct {
	ConfigName *string
	Message    *string
	Status     *string
	Versions   *[]string
	Version    *string
}

func parseMiddlewareResponse(body []byte) (*DetailMessage, error) {
	var dest DetailMessage
	if err := json.Unmarshal(body, &dest); err != nil {
		return nil, err
	}
	return &dest, nil
}

func (r GetHealthcheckResponse) Result() (*HealthCheckResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 503:
		if r.JSON503.Error == nil {
			return nil, errors.New("service unavailable")
		} else {
			return nil, errors.New(*r.JSON503.Error)
		}
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1ServiceinfoResponse) Result() (*ServiceInfoResponse, error) {
	switch r.StatusCode() {
	case 200:
		if r.JSON200 != nil {
			return r.JSON200, nil
		}
		return nil, fmt.Errorf("empty response for status 200")
	case 401:
		if r.JSON401 != nil {
			return nil, errors.New(r.JSON401.Message)
		}
		return nil, fmt.Errorf("%d %s", r.StatusCode(), http.StatusText(r.StatusCode()))
	case 403:
		if r.JSON403 != nil {
			msg := r.JSON403.Message
			if r.JSON403.Message == "" {
				middlewareResponse, err := parseMiddlewareResponse(r.Body)
				if err != nil {
					return nil, err
				}
				msg = middlewareResponse.Detail
			}
			return nil, errors.New(msg)
		}
		return nil, fmt.Errorf("%d %s", r.StatusCode(), http.StatusText(r.StatusCode()))
	case 404:
		if r.JSON404 != nil {
			return nil, errors.New(r.JSON404.Message)
		}
		return nil, fmt.Errorf("%d %s", r.StatusCode(), http.StatusText(r.StatusCode()))
	case 500:
		if r.JSON500 != nil {
			return nil, errors.New(r.JSON500.Message)
		}
		return nil, fmt.Errorf("%d %s", r.StatusCode(), http.StatusText(r.StatusCode()))
	default:
		return nil, fmt.Errorf("unexpected status code: %d %s", r.StatusCode(), http.StatusText(r.StatusCode()))
	}
}

func (r DeleteV1VecuResponse) Result() (*DeleteListResponse, error) {
	switch r.StatusCode() {
	case 207:
		return r.JSON207, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VecuResponse) Result(sorted bool) (*ListVECUResponse, error) {
	switch r.StatusCode() {
	case 200:
		vecuList := *r.JSON200
		if sorted {
			slices.SortFunc(vecuList, func(a, b VECUStatusResponse) int {
				return cmp.Compare(a.DisplayName, b.DisplayName)
			})
		}
		return &vecuList, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PostV1VecuResponse) Result() (*CreateVECUObjectResponse, error) {
	switch r.StatusCode() {
	case 202:
		return r.JSON202, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VecuAccessTokenResponse) Result() (*AccessTokenResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VecuConfigResponse) Result() (*ListVECUConfigResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PostV1VecuConfigResponse) Result() (*UploadConfigResponse, error) {
	switch r.StatusCode() {
	case 201:
		return r.JSON201, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r DeleteV1VecuConfigConfigNameResponse) Result() (*DeleteConfigResponse, error) {
	switch r.StatusCode() {
	case 207:
		return r.JSON207, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VecuConfigConfigNameResponse) Result() (*openapi_types.File, error) {
	switch r.StatusCode() {
	case 200:
		return r.YAML200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PutV1VecuConfigConfigNameResponse) Result() (any, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PutV1QuotaConfigNameResponse) Result() (*PutQuotaResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1QuotaConfigNameResponse) Result() (*GetQuotaResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	// case 422:
	// 	return nil, errors.New(r.JSON422.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1QuotaResponse) Result() (*ListGetQuotasResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VecuQuotaResponse) Result() (*QuotaResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r DeleteV1VecuVecuIdOrNameResponse) Result() (*CommandResponse, error) {
	switch r.StatusCode() {
	case 202:
		return r.JSON202, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VecuVecuIdOrNameResponse) Result() (*VECUStatusResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PutV1VecuVecuIdOrNameResponse) Result() (any, error) {
	switch r.StatusCode() {
	case 202:
		return r.JSON202, nil
	case 207:
		return r.JSON207, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PutV1VecuVecuIdOrNamePartitionResponse) Result() (any, error) {
	switch r.StatusCode() {
	case 202:
		return r.JSON202, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r DeleteV1SecretResponse) Result() error {
	switch r.StatusCode() {
	case 200, 204:
		return nil
	case 400:
		return errors.New(r.JSON400.Message)
	case 401:
		return errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return err
			}
			msg = middlewareResponse.Detail
		}
		return errors.New(msg)
	case 404:
		return errors.New(r.JSON404.Message)
	case 500:
		return errors.New(r.JSON500.Message)
	default:
		return fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1SecretResponse) Result() (*ListSecretResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PostV1SecretResponse) Result() (*CreateSecretResponse, error) {
	switch r.StatusCode() {
	case 201:
		return r.JSON201, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 409:
		return nil, errors.New(r.JSON409.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PutV1SecretResponse) Result() (*UpdateSecretResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1WhoamiResponse) Result() (*WhoAmIResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VmResponse) Result(sorted bool) (*ListvmResponse, error) {
	switch r.StatusCode() {
	case 200:
		vmList := *r.JSON200
		if sorted {
			slices.SortFunc(vmList, func(a, b VmStatusResponse) int {
				return cmp.Compare(a.Name, b.Name)
			})
		}
		return &vmList, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VmConfigResponse) Result() (*ListVMConfigResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VmConfigResourcesResponse) Result() (*ListVMConfigResourcesResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VmConfigConfigNameResponse) Result() (*VMConfiguration, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r DeleteV1VmConfigConfigNameResponse) Result() (any, error) {
	switch r.StatusCode() {
	case 202:
		if r.JSON202 == nil {
			return nil, fmt.Errorf("unexpected empty response for status 202")
		}
		return &VMConfigDeleteAcceptedResponse{
			ConfigName: r.JSON202.ConfigName,
			Message:    r.JSON202.Message,
			Status:     r.JSON202.Status,
			Versions:   r.JSON202.Versions,
		}, nil
	case 207:
		return r.JSON207, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 409:
		return nil, errors.New(r.JSON409.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r DeleteV1VmConfigConfigNameVersionResponse) Result() (*VMConfigDeleteAcceptedResponse, error) {
	switch r.StatusCode() {
	case 202:
		if r.JSON202 == nil {
			return nil, fmt.Errorf("unexpected empty response for status 202")
		}
		return &VMConfigDeleteAcceptedResponse{
			ConfigName: r.JSON202.ConfigName,
			Message:    r.JSON202.Message,
			Status:     r.JSON202.Status,
			Version:    r.JSON202.Version,
		}, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 409:
		return nil, errors.New(r.JSON409.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r GetV1VmVmIdResponse) Result() (*VmStatusResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PostV1VmResponse) Result() (*CreateVMObjectResponse, error) {
	switch r.StatusCode() {
	case 202:
		return r.JSON202, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PostV1VmConfigConfigNameResponse) Result() (*VmUploadConfigResponse, error) {
	switch r.StatusCode() {
	case 201:
		return r.JSON201, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r PutV1VmVmIdResponse) Result() (any, error) {
	switch r.StatusCode() {
	case 202:
		return r.JSON202, nil
	case 207:
		if r.JSON207 != nil && len(*r.JSON207) == 0 {
			return nil, fmt.Errorf("empty response list")
		}
		return r.JSON207, nil
	case 400:
		return nil, fmt.Errorf("%s", r.JSON400.Message)
	case 401:
		return nil, fmt.Errorf("%s", r.JSON401.Message)
	case 403:
		return nil, fmt.Errorf("%s", r.JSON403.Message)
	case 404:
		return nil, fmt.Errorf("%s", r.JSON404.Message)
	case 500:
		return nil, fmt.Errorf("%s", r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r UploadConfigResponse) String() string {
	return fmt.Sprintf(`Created vECU Configuration
--------------------------
NAME:         %s
TYPE:         %s
VERSION:      %s
RELEASE_DATE: %s
DESCRIPTION:  %s
`,
		r.Configuration.ConfigName,
		r.Configuration.InstanceType,
		r.Configuration.Version.Version,
		func() string {
			if r.Configuration.Version.ReleaseDate == nil {
				return "N/A"
			} else {
				return r.Configuration.Version.ReleaseDate.Format(time.DateOnly)
			}
		}(),
		r.Configuration.Version.Description,
	)
}

func (r VmUploadConfigResponse) String() string {
	return fmt.Sprintf(`Created VM Configuration
----------------------
NAME:          %s
VERSION:       %s
INSTANCE_TYPE: %s
RELEASE_DATE:  %s
DESCRIPTION:   %s
QUOTA:         %d
MESSAGE:       %s
`,
		r.Configuration.ConfigName,
		r.Configuration.Version.Version,
		func() string {
			if r.Configuration.Version.InstanceType == nil {
				return "N/A"
			}
			return *r.Configuration.Version.InstanceType
		}(),
		func() string {
			if r.Configuration.Version.ReleaseDate == nil {
				return "N/A"
			}
			return r.Configuration.Version.ReleaseDate.Format(time.DateOnly)
		}(),
		r.Configuration.Version.Description,
		r.Configuration.Quota,
		r.Message,
	)
}

func (r GetV1VersioninfoResponse) Result() (*VersionInfoResponse, error) {
	switch r.StatusCode() {
	case 200:
		return r.JSON200, nil
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r DeleteV1VmResponse) Result() (*DeleteVMListResponse, error) {
	switch r.StatusCode() {
	case 207:
		return r.JSON207, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}

func (r DeleteV1VmVmIdResponse) Result() (*VmCommandResponse, error) {
	switch r.StatusCode() {
	case 202:
		return r.JSON202, nil
	case 400:
		return nil, errors.New(r.JSON400.Message)
	case 401:
		return nil, errors.New(r.JSON401.Message)
	case 403:
		msg := r.JSON403.Message
		if r.JSON403.Message == "" {
			middlewareResponse, err := parseMiddlewareResponse(r.Body)
			if err != nil {
				return nil, err
			}
			msg = middlewareResponse.Detail
		}
		return nil, errors.New(msg)
	case 404:
		return nil, errors.New(r.JSON404.Message)
	case 409:
		return nil, errors.New(r.JSON409.Message)
	case 500:
		return nil, errors.New(r.JSON500.Message)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", r.StatusCode())
	}
}
