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

// vecuconfigDeleteCmd represents the vecuconfigDelete command
var vecuconfigDeleteCmd = &cobra.Command{
	Use:   "delete <config>",
	Short: "Delete a vECU configuration",
	Long:  `Deletes a vECU configuration based on configuration name and configuration version.`,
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

		resp, err := c.DeleteVecuConfigurationFile(
			context.Background(),
			vecuConfigName,
			[]api.Version{vecuConfigVersion},
		)

		if err != nil {
			return err
		}

		respConfigName := resp.ConfigName

		errorOccurred := false

		for _, respDeletedVersion := range resp.DeletedVersions {
			if respDeletedVersion.StatusCode != 200 {
				fmt.Printf("❌ %s %s: %s\n", respConfigName, respDeletedVersion.Version, respDeletedVersion.Message)
				errorOccurred = true
			} else {
				fmt.Printf("✅ DELETE vECU Configuration %s: %s\n", respConfigName, respDeletedVersion.Message)
			}
		}

		if errorOccurred {
			return fmt.Errorf("errors occurred during deletion")
		}

		return nil
	},
}

func init() {
	vecuconfigCmd.AddCommand(vecuconfigDeleteCmd)
	vecuconfigDeleteCmd.Flags().StringVar(&vecuConfigVersion, "version", "", "Version of the vecu configuration to delete")

	err := vecuconfigDeleteCmd.RegisterFlagCompletionFunc("version", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		vecuConfigName := args[0]
		return cobracompletion.GetVecuConfigurationVersionsCompletionList(vecuConfigName, toComplete)
	})
	cobra.CheckErr(err)

	err = vecuconfigDeleteCmd.MarkFlagRequired("version")
	cobra.CheckErr(err)
}
