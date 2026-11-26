/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"context"
	"fmt"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var (
	secretUpdateRegistryURL      string
	secretUpdateRegistryUsername string
	secretUpdateRegistryPassword string
)

var secretUpdateCmd = &cobra.Command{
	Use:   "update <secretName>",
	Short: "Update a registry secret",
	Long:  `Updates an existing registry secret.`,
	Example: `vecu secret update <secret-name> --registry-url <url> --registry-username <username> --registry-password <password>
vecu secret update my-example-secret --registry-url my.example.registry.cloud --registry-username uia12345 --registry-password ExamplePassword123!		// Update a secret with the specified registry credentials`,

	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetSecretNamesCompletionList(toComplete)
	},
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

		res, err := c.UpdateSecret(context.Background(), api.CreateUpdateSecretRequest{
			SecretName:       secretName,
			RegistryUrl:      secretUpdateRegistryURL,
			RegistryUsername: secretUpdateRegistryUsername,
			RegistryPassword: secretUpdateRegistryPassword,
		})
		if err != nil {
			return err
		}

		fmt.Println(res.Message)
		fmt.Println("✅ UPDATE secret successful")
		return nil
	},
}

func init() {
	secretCmd.AddCommand(secretUpdateCmd)
	secretUpdateCmd.Flags().StringVar(&secretUpdateRegistryURL, "registry-url", "", "Registry URL (domain only, without protocol)")
	secretUpdateCmd.Flags().StringVar(&secretUpdateRegistryUsername, "registry-username", "", "Registry username")
	secretUpdateCmd.Flags().StringVar(&secretUpdateRegistryPassword, "registry-password", "", "Registry password")

	cobra.CheckErr(secretUpdateCmd.MarkFlagRequired("registry-url"))
	cobra.CheckErr(secretUpdateCmd.MarkFlagRequired("registry-username"))
	cobra.CheckErr(secretUpdateCmd.MarkFlagRequired("registry-password"))
}
