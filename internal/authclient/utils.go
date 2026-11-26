/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package authclient

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func ExtractClaims(tokenString string) (*jwt.MapClaims, error) {
	claims := jwt.MapClaims{}
	_, _, err := jwt.NewParser().ParseUnverified(tokenString, &claims)
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}
	return &claims, nil
}

func IsTokenValidForSeconds(token string, refreshThreshold int) (bool, error) {
	claims, err := ExtractClaims(token)
	if err != nil {
		return false, err
	}
	exp, err := claims.GetExpirationTime()
	if err != nil {
		return false, err
	}

	now := time.Now()
	if exp.Sub(now) < time.Duration(refreshThreshold)*time.Second {
		return true, nil
	}
	return false, nil
}
