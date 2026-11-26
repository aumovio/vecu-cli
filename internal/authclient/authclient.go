/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package authclient

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/pkg/browser"
)

const (
	RefreshThresholdSeconds int = 120
)

var (
	ErrVecuLoginRequired = errors.New(`vecu-tools requires login.
Please run "vecu auth login" or "vecu config set-project" to login and/or set a project.

Example: vecu config set-project https://<environment>.<host>/<project>/api`)
	ErrAccessTokenExpired  = errors.New("access token expired or malformed")
	ErrRefreshTokenExpired = errors.New(`refresh token expired or malformed.
Please run 'vecu auth login' to obtain a new token`)
)

type AuthResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationUri         string `json:"verification_uri"`
	VerificationUriComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

func (k *AuthResponse) String() string {
	return fmt.Sprintf("Device Code: %s\nUser Code: %s\nVerification URI: %s\nVerification URI Complete: %s\nExpires In: %d seconds\nInterval: %d seconds",
		k.DeviceCode, k.UserCode, k.VerificationUri, k.VerificationUriComplete, k.ExpiresIn, k.Interval)
}

type Token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Error        string `json:"error,omitempty"`
}

type TokenMap map[string]Token

func (r *Token) accessTokenExpired() (bool, error) {
	return IsTokenValidForSeconds(r.AccessToken, RefreshThresholdSeconds)
}

func (r *Token) refreshTokenExpired() (bool, error) {
	return IsTokenValidForSeconds(r.RefreshToken, 0)
}

type ServiceAuthInfo struct {
	KeycloakUrl string
	CliClientId string
	Scope       string
}

type AuthClient struct {
	deviceAuthEndpoint string
	tokenEndpoint      string
	vsdvClientId       string
	vsdvScope          string
}

func New(serviceAuthInfo ServiceAuthInfo) (*AuthClient, error) {
	oidcProvider := NewOIDCProvider(serviceAuthInfo.KeycloakUrl)
	resp, err := oidcProvider.Discover()
	if err != nil {
		return nil, err
	}

	deviceAuthEndpoint := &resp.DeviceAuthEndpoint
	tokenEndpoint := &resp.TokenEndpoint

	return &AuthClient{
		deviceAuthEndpoint: *deviceAuthEndpoint,
		tokenEndpoint:      *tokenEndpoint,
		vsdvClientId:       serviceAuthInfo.CliClientId,
		vsdvScope:          serviceAuthInfo.Scope,
	}, nil
}

// updateTokenInCache stores or updates the token for a specific keycloakUrl
// in the backend_token cache file. It preserves existing tokens for other Keycloak servers.
func (ac *AuthClient) updateTokenInCache(keycloakUrl string, token Token) error {
	var tokens TokenMap

	// 1. check if backend token is already cached
	err := config.CacheLoad("backend_token", &tokens)
	if err != nil {
		if err == config.ErrCacheMiss {
			tokens = make(TokenMap)
		} else {
			return err
		}
	}

	// 2. update or insert the token for the given keycloakUrl
	tokens[keycloakUrl] = token

	// 3. save the updated token map back to the cache
	return config.CacheSave("backend_token", tokens)
}

// loadTokenFromCache retrieves the token associated with a specific keycloakUrl
// from the cached backend_token file. If the token is not found, it returns ErrCacheMiss
func (ac *AuthClient) loadTokenFromCache(keycloakUrl string) (*Token, error) {
	var tokens TokenMap

	// 1. check if backend token is already cached
	err := config.CacheLoad("backend_token", &tokens)
	if err != nil {
		slog.Debug("Cache load failed, deleting corrupted backend_token...", "ERROR", err)
		err = config.CacheDelete("backend_token")
		if err != nil {
			return nil, err
		}
	}

	// 2. check if a token exists for the given keycloakUrl in the cached token map
	token, ok := tokens[keycloakUrl]
	if !ok {
		return nil, config.ErrCacheMiss
	}

	return &token, nil
}

// Requests new token and saves it to cache and returns the access token.
// Should be used when refresh token has been expired or first authentication
func (ac *AuthClient) Login(keycloakUrl string, noBrowser bool) (*Token, error) {
	// No token cached or refresh token expired, issue new token
	token, err := ac.getToken(noBrowser)
	if err != nil {
		return nil, err
	}
	err = ac.updateTokenInCache(keycloakUrl, *token)
	if err != nil {
		return nil, err
	}
	return token, nil
}

// Requests a refresh of the token using provided refresh token
// saves it to cache and returns the access token.
// Should be used when access token has been expired and refresh token is valid.
func (ac *AuthClient) RefreshToken(keycloakUrl string, refreshToken string) (*Token, error) {
	token, err := ac.requestRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("refreshing token failed with message '%w'. If token is expired then relogin with command 'vecu auth login'", err)
	}
	err = ac.updateTokenInCache(keycloakUrl, *token)
	if err != nil {
		return nil, err
	}
	return token, nil
}

func (ac *AuthClient) LoadAndVerifyToken(keycloakUrl string) (*Token, error) {
	var token *Token
	token, err := ac.loadTokenFromCache(keycloakUrl)
	if err == config.ErrCacheMiss {
		return nil, ErrVecuLoginRequired
	} else if err != nil {
		return nil, err
	}

	refreshTokenExpired, err := token.refreshTokenExpired()
	if err != nil || refreshTokenExpired {
		// refresh token malformed or expired
		return token, ErrRefreshTokenExpired
	}

	accessTokenExpired, err := token.accessTokenExpired()
	if err != nil || accessTokenExpired {
		// access token malformed or expired
		return token, ErrAccessTokenExpired
	}

	return token, nil
}

func (ac *AuthClient) getToken(noBrowser bool) (*Token, error) {
	keycloakDeviceAuthResponse, err := ac.requestDeviceAuth()

	if err != nil {
		return nil, err
	}
	if !noBrowser {
		err = browser.OpenURL(keycloakDeviceAuthResponse.VerificationUriComplete)

		if err != nil {
			fmt.Printf("Warning: Failed to open browser: %s\n", err.Error())
		}
	}

	fmt.Println("If you are not automatically redirected to the Keycloak login page, please open the following URL in your browser:")
	fmt.Println(keycloakDeviceAuthResponse.VerificationUriComplete)

	resp, err := ac.requestToken(keycloakDeviceAuthResponse.DeviceCode, keycloakDeviceAuthResponse.Interval)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (ac *AuthClient) requestDeviceAuth() (*AuthResponse, error) {
	data := url.Values{}
	data.Set("client_id", ac.vsdvClientId)
	data.Set("scope", ac.vsdvScope)

	req, err := http.NewRequest("POST", ac.deviceAuthEndpoint, strings.NewReader(data.Encode()))

	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New(res.Status)
	}

	body, err := io.ReadAll(res.Body)

	if err != nil {
		return nil, err
	}
	var response AuthResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (ac *AuthClient) requestToken(deviceCode string, interval int) (*Token, error) {
	data := url.Values{}
	data.Set("client_id", ac.vsdvClientId)
	data.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
	data.Set("device_code", deviceCode)

	for {
		time.Sleep(time.Duration(interval) * time.Second)

		req, err := http.NewRequest("POST", ac.tokenEndpoint, strings.NewReader(data.Encode()))

		if err != nil {
			return nil, err
		}

		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}

		body, err := io.ReadAll(res.Body)

		if err != nil {
			return nil, err
		}
		var response Token
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, err
		}

		switch res.StatusCode {
		case http.StatusOK:
			if response.Error != "" {
				return nil, fmt.Errorf("error from Keycloak: %s", response.Error)
			}
			return &response, nil
		case http.StatusBadRequest:
			switch response.Error {
			case "authorization_pending":
				// Authorization is still pending, continue polling
				continue
			case "slow_down":
				// The server is asking us to slow down, wait for a bit longer before retrying
				interval += 5
				continue
			default:
				return nil, fmt.Errorf("error from Keycloak: %s", response.Error)
			}
		}
	}
}

func (ac *AuthClient) requestRefreshToken(refreshToken string) (*Token, error) {
	data := url.Values{}
	data.Set("client_id", ac.vsdvClientId)
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", refreshToken)

	req, err := http.NewRequest("POST", ac.tokenEndpoint, strings.NewReader(data.Encode()))

	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	switch res.StatusCode {
	case http.StatusOK:
		body, err := io.ReadAll(res.Body)

		if err != nil {
			return nil, err
		}
		var response Token
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, err
		}
		return &response, nil
	default:
		return nil, fmt.Errorf("token refresh failed with status: '%s'", res.Status)
	}
}
