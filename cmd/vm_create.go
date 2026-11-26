/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"
)

var createVmConfigName string
var createVmConfigVersion string
var createVmNoWait = false

// VmCreateCmd is the vm create command
var VmCreateCmd = &cobra.Command{
	Use:   "create <VmName> --config-name <ConfigName> [--config-version <ConfigVersion>] [--no-wait]",
	Short: "Create a new EC2 VM Instance",
	Long: `Creates a new EC2 Windows virtual machine with the specified display name and configuration.
Autocompletion is available for the --config-name and --config-version flags.
The --config-name flag is required.
If --config-version flag is not set, the latest version of the VM configuration is used.`,
	Example: `vecu vm create <user>-vm --config-name <ConfigName>			// create a VM using the latest version 
vecu vm create <user>-vm --config-name <ConfigName> --config-version <ConfigVersion>	// create a VM using a specific configuration version`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
		}
		displayName := args[0]

		fmt.Printf("CREATE VM: %s\n", displayName)

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		ctx := context.Background()

		var configVersion *string
		if createVmConfigVersion != "" {
			configVersion = &createVmConfigVersion
		}

		res, err := c.CreateVm(ctx, api.PostV1VmJSONRequestBody{
			DisplayName:   displayName,
			ConfigName:    createVmConfigName,
			ConfigVersion: configVersion,
		})
		if err != nil {
			return err
		}

		fmt.Println("✅ VM CREATE requested")

		if res.Message != nil {
			fmt.Printf("ℹ️  %s\n", *res.Message)
		}

		if createVmNoWait {
			return nil
		}

		s := spinner.New(
			spinner.CharSets[11],
			100*time.Millisecond,
			spinner.WithColor("blue"),
			spinner.WithSuffix(" CREATE in progress.."),
			spinner.WithFinalMSG("✅ VM CREATE successful\n"),
		)

		s.Start()
		defer s.Stop()

		err = c.PollForVmState(ctx, res.DisplayName, []api.VMStatus{api.VMStatusRunning, api.VMStatusStopped}, func(msg string) {
			s.Suffix = fmt.Sprintf("  VM Status: %s", msg)
		})

		if err != nil {
			s.FinalMSG = "❌ VM CREATE failed\n"
			return err
		}

		s.Stop()

		return nil
	},
}

func init() {
	vmCmd.AddCommand(VmCreateCmd)
	VmCreateCmd.Flags().StringVar(&createVmConfigName, "config-name", "", "Name of the VM configuration to use (required)")
	VmCreateCmd.Flags().StringVar(&createVmConfigVersion, "config-version", "", "Version of the VM configuration (optional, uses latest if not specified)")
	VmCreateCmd.Flags().BoolVar(&createVmNoWait, "no-wait", false, "Do not wait for VM creation to be complete")
	_ = VmCreateCmd.MarkFlagRequired("config-name")
}
