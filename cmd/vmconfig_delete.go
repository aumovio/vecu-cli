/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"net/http"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var vmConfigDeleteVersion string

var vmconfigDeleteCmd = &cobra.Command{
	Use:   "delete <vmConfigName> [--version <version>]",
	Short: "Delete VM configurations",
	Long:  `Deletes a VM configuration by name or by name and version (--version).`,
	Example: `
#Delete a VM configuration by name (Deletes all versions of the configuration)
vecu vmconfig delete test_config

#Delete a specific version of a VM configuration
vecu vmconfig delete test_config --version v1.0.0`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVmConfigurationNamesCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
		}

		vmConfigName := args[0]

		serverURL, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverURL)
		if err != nil {
			return err
		}

		if vmConfigDeleteVersion == "" {
			result, err := c.DeleteVmConfiguration(context.Background(), vmConfigName, nil)
			if err != nil {
				return err
			}

			switch parsed := result.(type) {
			case *api.VMConfigDeleteAcceptedResponse:
				msg := "delete accepted"
				if parsed.Message != nil {
					msg = *parsed.Message
				}
				fmt.Printf("✅ DELETE VM configuration %s: %s\n", vmConfigName, msg)
				return nil
			case *api.DeleteConfigResponse:
				errorOccurred := false
				for _, deletedVersion := range parsed.DeletedVersions {
					if deletedVersion.StatusCode < http.StatusOK || deletedVersion.StatusCode >= http.StatusMultipleChoices {
						fmt.Printf("❌ %s %s: %s\n", parsed.ConfigName, deletedVersion.Version, deletedVersion.Message)
						errorOccurred = true
					} else {
						fmt.Printf("✅ DELETE VM configuration %s %s: %s\n", parsed.ConfigName, deletedVersion.Version, deletedVersion.Message)
					}
				}
				if errorOccurred {
					return fmt.Errorf("errors occurred during deletion")
				}
				return nil
			}

			return fmt.Errorf("unexpected response type: %T", result)
		}

		resp, err := c.DeleteVmConfigurationVersion(context.Background(), vmConfigName, vmConfigDeleteVersion)
		if err != nil {
			return err
		}

		msg := "delete accepted"
		if resp.Message != nil {
			msg = *resp.Message
		}
		fmt.Printf("✅ DELETE VM configuration %s %s: %s\n", vmConfigName, vmConfigDeleteVersion, msg)
		return nil
	},
}

func init() {
	vmConfigCmd.AddCommand(vmconfigDeleteCmd)
	vmconfigDeleteCmd.Flags().StringVar(&vmConfigDeleteVersion, "version", "", "Version of the VM configuration to delete")

	err := vmconfigDeleteCmd.RegisterFlagCompletionFunc("version", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		vmConfigName := args[0]
		return cobracompletion.GetVmConfigurationVersionsCompletionList(vmConfigName, toComplete)
	})
	cobra.CheckErr(err)
}
