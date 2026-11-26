/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"context"
	"fmt"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var (
	secretRegistryURL      string
	secretRegistryUsername string
	secretRegistryPassword string
)

var secretCreateCmd = &cobra.Command{
	Use:   "create <secretName>",
	Short: "Create a registry secret",
	Long:  `Creates a new secret used for image registry authentication.`,
	Example: `vecu secret create <secret-name> --registry-url <url> --registry-username <username> --registry-password <password>
vecu secret create my-example-secret --registry-url my.example.registry.cloud --registry-username uia12345 --registry-password ExamplePassword123!		// create a secret with the specified registry credentials`,

	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
		}

		secretName := args[0]

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		res, err := c.CreateSecret(context.Background(), api.CreateUpdateSecretRequest{
			SecretName:       secretName,
			RegistryUrl:      secretRegistryURL,
			RegistryUsername: secretRegistryUsername,
			RegistryPassword: secretRegistryPassword,
		})
		if err != nil {
			return err
		}

		fmt.Println(res.Message)
		fmt.Println("✅ CREATE secret successful")
		return nil
	},
}

func init() {
	secretCmd.AddCommand(secretCreateCmd)
	secretCreateCmd.Flags().StringVar(&secretRegistryURL, "registry-url", "", "Registry URL (domain only, without protocol)")
	secretCreateCmd.Flags().StringVar(&secretRegistryUsername, "registry-username", "", "Registry username")
	secretCreateCmd.Flags().StringVar(&secretRegistryPassword, "registry-password", "", "Registry password")

	cobra.CheckErr(secretCreateCmd.MarkFlagRequired("registry-url"))
	cobra.CheckErr(secretCreateCmd.MarkFlagRequired("registry-username"))
	cobra.CheckErr(secretCreateCmd.MarkFlagRequired("registry-password"))
}
