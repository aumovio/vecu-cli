/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// varVmIdCmd represents the vm id command
var varVmIdCmd = &cobra.Command{
	Use:   "id <vmName>",
	Short: "Retrieve EC2 Windows VM ID by name",
	Long: `Retrieves the AWS EC2 Windows instance ID for the virtual machine with the specified name that was created in the project.

This command is useful for automation or scripts that require the instance identifier. `,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVmCompletionList(toComplete)
	},

	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
		}
		vmName := args[0]

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		vmId, err := c.GetVmId(context.Background(), vmName)
		if err != nil {
			return err
		}

		fmt.Println(*vmId)
		return nil
	},
}

func init() {
	vmCmd.AddCommand(varVmIdCmd)
}
