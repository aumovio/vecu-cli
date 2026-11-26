/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"crypto/tls"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path"
)

func getCert() (tls.Certificate, error) {
	userhome, err := os.UserHomeDir()
	if err != nil {
		return tls.Certificate{}, err
	}

	ssl_bundle := path.Join(userhome, ".ccp", "client.bundle.pem")
	ssl_key := path.Join(userhome, ".ccp", "client.key.pem")

	cert, err := tls.LoadX509KeyPair(ssl_bundle, ssl_key)

	return cert, err
}

func GetAuthenticatedHttpClient() (*http.Client, error) {
	cert, err := getCert()
	if err != nil {
		return nil, err
	}

	tls_config := tls.Config{Certificates: []tls.Certificate{cert}, InsecureSkipVerify: true}
	tr := &http.Transport{
		TLSClientConfig: &tls_config,
	}
	cookies, err := cookiejar.New(&cookiejar.Options{})
	if err != nil {
		return nil, err
	}

	client := &http.Client{
		Transport: tr,
		Jar:       cookies,
	}

	return client, nil
}
