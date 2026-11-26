/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"fmt"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var authLoginNoBrowser bool

// authloginCmd represents the authlogin command
var authloginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate via browser to retrieve token",
	Long:  `Initiates authentication for the current project, typically by opening a browser window, to retrieve a refresh token for secure access.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		serviceInfo, err := apiclient.FetchServiceInfo(serverUrl, apiclient.DummyBearerToken)
		if err != nil {
			return err
		}

		authClient, err := apiclient.GetAuthClientUsingServiceInfo(serviceInfo)
		if err != nil {
			return err
		}

		_, err = authClient.Login(*serviceInfo.KeycloakUrl, authLoginNoBrowser)

		if err != nil {
			return err
		}

		fmt.Println("Login successful")

		err = apiclient.UpdateAuthInfoInCache(serverUrl, serviceInfo)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	authCmd.AddCommand(authloginCmd)
	authloginCmd.Flags().BoolVar(&authLoginNoBrowser, "no-browser", false, "do not open browser for login")
}
