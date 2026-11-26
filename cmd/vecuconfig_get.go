/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// vecuconfigGetCmd represents the vecuconfig get command
var vecuconfigGetCmd = &cobra.Command{
	Use:   "get <config>",
	Short: "Get the vECU configuration by name",
	Long:  `Prints the vECU configuration identified by name to stdout.`,
	Example: `
Write output to stdout:
vecu vecuconfig get ad_cockpit_hpc --version 1.0.0

Redirect to file:
vecu vecuconfig get ad_cockpit_hpc --version 1.0.0 > ad_cockpit_hpc_1.0.0.yaml`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVecuConfigurationNamesCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
		}

		vecuConfigName := args[0]

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		configFileData, err := c.GetVecuConfigurationFileByConfigName(context.Background(), vecuConfigName, vecuConfigVersion)

		if err != nil {
			return err
		}

		// Print configfileData to stdout
		os.Stdout.Write(configFileData[:])

		return nil
	},
}

func init() {
	vecuconfigCmd.AddCommand(vecuconfigGetCmd)
	vecuconfigGetCmd.Flags().StringVar(&vecuConfigVersion, "version", "", "Version of the vecu configuration to get (default: latest version)")

	err := vecuconfigGetCmd.RegisterFlagCompletionFunc("version", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		vecuConfigName := args[0]
		return cobracompletion.GetVecuConfigurationVersionsCompletionList(vecuConfigName, toComplete)
	})
	cobra.CheckErr(err)
}
