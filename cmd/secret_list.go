/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var secretListOutputFormat string

var secretListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured secrets",
	Long:  `Lists all configured registry secrets.`,
	Example: `vecu secret list
vecu secret list		// list all configured secrets`,

	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 0 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected no arguments, got %d", len(args))
		}

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		secretList, err := c.GetSecretList(context.Background())
		if err != nil {
			return err
		}

		return printSecretList(*secretList, secretListOutputFormat)
	},
}

func init() {
	secretCmd.AddCommand(secretListCmd)
	secretListCmd.Flags().StringVarP(&secretListOutputFormat, "output", "o", "table", "Output format (table, json)")
}

func printSecretList(secretList api.ListSecretResponse, outputFormat string) error {
	switch outputFormat {
	case "table":
		const secretFormat = "%-40s %-25s\n"
		fmt.Printf(secretFormat, "SECRET_NAME", "CREATED_AT")
		for _, secret := range secretList {
			createdAt := ""
			if secret.CreatedAt != nil {
				createdAt = secret.CreatedAt.In(time.Local).Format(time.RFC3339)
			}
			fmt.Printf(secretFormat, secret.SecretName, createdAt)
		}
	case "json":
		secretListJSON, err := json.MarshalIndent(secretList, "", "  ")
		if err != nil {
			return err
		}
		os.Stdout.Write(secretListJSON[:])
	default:
		return fmt.Errorf("unsupported output format: %s", outputFormat)
	}

	return nil
}
