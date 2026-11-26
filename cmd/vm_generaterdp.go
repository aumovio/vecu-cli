/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// varVmGenerateRdpCmd represents the vm generate-rdp command
var varVmGenerateRdpCmd = &cobra.Command{
	Use:   "generate-rdp <vmName>",
	Short: "Generate an RDP file for an EC2 Windows VM by name",
	Long:  `Generates a Remote Desktop Protocol (.rdp) file to connect to an EC2 Windows virtual machine with the specified name that was created in the project.`,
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

		// Only block RDP generation if CanGenerateRdp is set and false
		if vmInfo.CanGenerateRdp != nil && !*vmInfo.CanGenerateRdp {
			fmt.Println("RDP file generation is not allowed for this VM.")
			return nil
		}

		rdpContent := fmt.Sprintf("full address:s:%s\nusername:s:%s", convertIpOrShowDefault(vmInfo.IpAddress), vmInfo.Username)
		rdpFileName := fmt.Sprintf("connect-%s.rdp", vmInfo.Name)
		rdpFilePath := filepath.Join(".", rdpFileName)

		err = os.WriteFile(rdpFilePath, []byte(rdpContent), 0600)
		if err != nil {
			return fmt.Errorf("failed to write RDP file: %w", err)
		}
		fmt.Printf("RDP file '%s' has been created.\n", rdpFileName)
		return nil
	},
}

func init() {
	vmCmd.AddCommand(varVmGenerateRdpCmd)
}
