/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// varVmInfoCmd represents the vm info command
var varVmInfoCmd = &cobra.Command{
	Use:   "info <vmName>",
	Short: "Print information about an EC2 Windows VM by name",
	Long: `Prints all available information about an EC2 Windows virtual machine with the specified name that was created in the project.

Output is printed in JSON format.`,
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

		vmInfo, err := c.GetVmInfo(context.Background(), vmName)
		if err != nil {
			return err
		}

		return printVmInfo(*vmInfo)
	},
}

func init() {
	vmCmd.AddCommand(varVmInfoCmd)
}

func printVmInfo(vmInfo api.VmStatusResponse) error {
	vmInfoJSON, err := json.MarshalIndent(vmInfo, "", "  ")
	if err != nil {
		return err
	}
	os.Stdout.Write(vmInfoJSON[:])
	return nil
}
