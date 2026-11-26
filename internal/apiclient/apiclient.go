/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/authclient"
	"github.com/aumovio/vecu-cli/internal/config"
)

const (
	DummyBearerToken string = "123"
)

const (
	authInfoCacheName string = "auth_info"
)

var (
	badRequestStatus          = fmt.Sprintf("%d %s", http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
	errTokenRefreshBadRequest = fmt.Errorf("token refresh failed with status: %s", badRequestStatus)
)

type ApiClient struct {
	Api api.ClientWithResponsesInterface
}

type AuthInfoMap map[string]api.ServiceInfoResponse

func New(serverUrl string) (*ApiClient, error) {
	serviceInfo, err := LoadAuthInfoFromCache(serverUrl)
	if err != nil && err != config.ErrCacheMiss {
		return nil, err
	}
	if err == config.ErrCacheMiss ||
		serviceInfo == nil ||
		serviceInfo.AuthType == nil ||
		serviceInfo.KeycloakUrl == nil ||
		serviceInfo.CliClientId == nil ||
		serviceInfo.Scope == nil {
		fetched, err := FetchServiceInfo(serverUrl, DummyBearerToken)
		if err != nil {
			return nil, err
		}
		serviceInfo = fetched
		err = UpdateAuthInfoInCache(serverUrl, fetched)
		if err != nil {
			return nil, err
		}
	}
	if serviceInfo == nil || serviceInfo.AuthType == nil {
		return nil, fmt.Errorf("service info not available")
	}
	if *serviceInfo.AuthType == api.VSDVKEYCLOAK {
		if serviceInfo.KeycloakUrl == nil || *serviceInfo.KeycloakUrl == "" {
			return nil, fmt.Errorf("keycloak URL missing in service info")
		}
		authClient, err := GetAuthClientUsingServiceInfo(serviceInfo)
		if err != nil {
			return nil, err
		}
		return newWithTokenAuth(serverUrl, func() (string, error) {
			token, err := authClient.LoadAndVerifyToken(*serviceInfo.KeycloakUrl)
			if err == authclient.ErrAccessTokenExpired {
				token, err = authClient.RefreshToken(*serviceInfo.KeycloakUrl, token.RefreshToken)
				if err != nil {
					return "", fmt.Errorf("token refresh failed: %w", err)
				}
			} else if err != nil {
				return "", fmt.Errorf("token verification failed: %w", err)
			}
			return token.AccessToken, nil
		})
	} else {
		return newWithCertificatesAuth(serverUrl)
	}
}

func NewWithLogin(serverUrl string, serviceInfo *api.ServiceInfoResponse, noBrowser bool, nonInteractive bool) (*ApiClient, error) {
	if *serviceInfo.AuthType == api.VSDVKEYCLOAK {
		authClient, err := GetAuthClientUsingServiceInfo(serviceInfo)
		if err != nil {
			return nil, err
		}
		return newWithTokenAuth(serverUrl, func() (string, error) {
			token, err := authClient.LoadAndVerifyToken(*serviceInfo.KeycloakUrl)
			if err == authclient.ErrVecuLoginRequired || err == authclient.ErrRefreshTokenExpired {
				if nonInteractive {
					return "", err
				}
				token, err = authClient.Login(*serviceInfo.KeycloakUrl, noBrowser)
				if err != nil {
					return "", fmt.Errorf("interactive login failed: %w", err)
				}
			} else if err == authclient.ErrAccessTokenExpired {
				token, err = authClient.RefreshToken(*serviceInfo.KeycloakUrl, token.RefreshToken)
				if err != nil {
					if strings.Contains(err.Error(), badRequestStatus) {
						if nonInteractive {
							return "", errTokenRefreshBadRequest
						}
						slog.Warn(fmt.Sprintf("%s - interactive login is required", errTokenRefreshBadRequest.Error()))
						token, err = authClient.Login(*serviceInfo.KeycloakUrl, noBrowser)
						if err != nil {
							return "", fmt.Errorf("interactive login failed: %w", err)
						}
						return token.AccessToken, nil
					}
					return "", fmt.Errorf("token refresh failed: %w", err)
				}
			} else if err != nil {
				return "", fmt.Errorf("token verification failed: %w", err)
			}
			return token.AccessToken, nil
		})
	} else {
		return newWithCertificatesAuth(serverUrl)
	}
}

func extractProjectIdAndApiUrl(serverUrl string) (string, string, error) {
	parsedUrl, err := url.Parse(serverUrl)
	if err != nil {
		return "", "", err
	}

	// disassemble the url to get the projectId
	projectId, _, found := strings.Cut(strings.TrimPrefix(parsedUrl.Path, "/"), "/")

	if !found {
		return "", "", fmt.Errorf("server url %s not valid (expected url format https://<domainname>/<project-id>/api)", serverUrl)
	}

	parsedUrl.Host = parsedUrl.Hostname() + ":8443"

	apiUrl := parsedUrl.String()
	return projectId, apiUrl, nil
}

func newWithTokenAuth(serverUrl string, getTokenFn func() (string, error)) (*ApiClient, error) {
	projectId, apiUrl, err := extractProjectIdAndApiUrl(serverUrl)
	if err != nil {
		return nil, err
	}

	api, err := api.NewClientWithResponses(apiUrl, api.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		token, err := getTokenFn()
		if err != nil {
			return fmt.Errorf("failed to get token: %w", err)
		}
		req.Header.Set("Authentication", fmt.Sprintf("Bearer %s", token))
		req.Header.Set("Project-Id", projectId)
		slog.Debug("HttpRequest", "url", req.URL, "requestBody", req.Body, "response", req.Response)
		return nil
	}))
	if err != nil {
		return nil, err
	}

	return &ApiClient{Api: api}, nil
}

func newWithCertificatesAuth(serverUrl string) (*ApiClient, error) {
	// Create a custom HTTP client with client certificates
	authenticatedHttpClient, err := GetAuthenticatedHttpClient()
	if err != nil {
		return nil, err
	}

	c, err := api.NewClientWithResponses(serverUrl, api.WithHTTPClient(authenticatedHttpClient), api.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		slog.Debug("HttpRequest", "url", req.URL, "requestBody", req.Body, "response", req.Response)
		return nil
	}))
	if err != nil {
		return nil, err
	}

	resp, err := c.GetHealthcheck(context.Background())

	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("healthcheck of backend failed with status %s", resp.Status)
	}

	return &ApiClient{Api: c}, nil
}

// LoadAuthInfoFromCache retrieves the auth info associated with a specific serverUrl
// from the cached auth_info file. If deletes auth_info file if corrupted or empty.
// If the auth info is not found, it returns ErrCacheMiss.
func LoadAuthInfoFromCache(serverUrl string) (*api.ServiceInfoResponse, error) {
	m := make(AuthInfoMap)
	if err := config.CacheLoad(authInfoCacheName, &m); err != nil {
		slog.Debug("Cache load failed, deleting corrupted auth_info...", "ERROR", err)
		err = config.CacheDelete(authInfoCacheName)
		if err != nil {
			return nil, err
		}
	}

	ai, ok := m[serverUrl]
	if !ok {
		return nil, config.ErrCacheMiss
	}

	return &ai, nil
}

// UpdateAuthInfoInCache stores or updates the auth info for a specific serverUrl
// in the auth_info cache file. It preserves existing tokens for other Keycloak servers.
func UpdateAuthInfoInCache(serverUrl string, authInfo *api.ServiceInfoResponse) error {
	m := make(AuthInfoMap)
	if err := config.CacheLoad(authInfoCacheName, &m); err != nil {
		if err == config.ErrCacheMiss {
			m = make(AuthInfoMap)
		} else {
			return err
		}
	} else if m == nil {
		m = make(AuthInfoMap)
	}

	m[serverUrl] = *authInfo

	return config.CacheSave(authInfoCacheName, m)
}

// GetAuthClientUsingServiceInfo creates an AuthClient from the service info configuration.
//
// This is a standalone helper function rather than a method on ApiClient because it is
// used during the authentication bootstrap process. The ApiClient requires a fully
// configured AuthClient to make authenticated requests, so this function must be called
// before the ApiClient can be initialized.
//
// The function validates that the required authentication fields (KeycloakUrl, CliClientId,
// Scope) are present in the service info, then constructs and returns a configured AuthClient
// ready to perform OAuth authentication flows.
func GetAuthClientUsingServiceInfo(serviceInfo *api.ServiceInfoResponse) (*authclient.AuthClient, error) {
	if serviceInfo.KeycloakUrl == nil {
		return nil, fmt.Errorf("keycloak_url is missing in authentication info")
	}
	if serviceInfo.CliClientId == nil {
		return nil, fmt.Errorf("cli_client_id is missing in authentication info")
	}
	if serviceInfo.Scope == nil {
		return nil, fmt.Errorf("scope is missing in authentication info")
	}
	authClient, err := authclient.New(authclient.ServiceAuthInfo{
		KeycloakUrl: *serviceInfo.KeycloakUrl,
		CliClientId: *serviceInfo.CliClientId,
		Scope:       *serviceInfo.Scope,
	})
	if err != nil {
		return nil, err
	}

	return authClient, nil
}
