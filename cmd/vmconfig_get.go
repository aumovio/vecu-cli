/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var vmConfigVersion string

var vmconfigGetCmd = &cobra.Command{
	Use:   "get <vmConfigName>",
	Short: "Get a VM configuration by name",
	Long:  `Retrieves a structured VM configuration as JSON.`,
	Example: `
vecu vmconfig get test_config --version 1.0.0 `,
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

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		vmConfig, err := c.GetVmConfiguration(context.Background(), vmConfigName, vmConfigVersion)
		if err != nil {
			return err
		}

		out, err := json.MarshalIndent(vmConfig, "", "  ")
		if err != nil {
			return err
		}

		_, _ = os.Stdout.Write(out)
		_, _ = os.Stdout.Write([]byte("\n"))
		return nil
	},
}

func init() {
	vmConfigCmd.AddCommand(vmconfigGetCmd)
	vmconfigGetCmd.Flags().StringVar(&vmConfigVersion, "version", "", "Version of the VM configuration to get (default: latest version)")

	err := vmconfigGetCmd.RegisterFlagCompletionFunc("version", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		vmConfigName := args[0]
		return cobracompletion.GetVmConfigurationVersionsCompletionList(vmConfigName, toComplete)
	})
	cobra.CheckErr(err)
}
