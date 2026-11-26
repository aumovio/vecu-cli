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
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"
)

var startVmNoWait = false

// varVmStartCmd represents the vm start command
var varVmStartCmd = &cobra.Command{
	Use:   "start <vmName>",
	Short: "Start an EC2 Windows VM by name",
	Long:  `Starts the EC2 Windows virtual machine with the specified name that was created in the project.`,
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

		fmt.Printf("START VM: %s\n", vmName)

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		ctx := context.Background()

		_, err = c.StartVm(ctx, vmName)

		if err != nil {
			return err
		}

		fmt.Println("✅ VM START requested")

		if startVmNoWait {
			return nil
		}

		s := spinner.New(
			spinner.CharSets[11],
			100*time.Millisecond,
			spinner.WithColor("blue"),
			spinner.WithSuffix(" START in progress.."),
			spinner.WithFinalMSG("✅ VM START successful\n"),
		)

		s.Start()
		defer s.Stop()

		err = c.PollForVmState(ctx, vmName, []api.VMStatus{api.VMStatusRunning}, func(msg string) {
			s.Suffix = fmt.Sprintf("  VM Status: %s", msg)
		})

		if err != nil {
			s.FinalMSG = "❌ VM START failed\n"
			return err
		}

		s.Stop()

		estimatedStop, err := c.GetVmEstimatedStop(ctx, vmName)
		if err != nil {
			return err
		}
		estimatedStopStr := convertVmEstimatedStopTimeOrShowDefault(estimatedStop)
		if estimatedStopStr != "" {
			fmt.Printf("🕒 Automatic VM STOP scheduled at: %s\n", estimatedStopStr)
		}

		return nil
	},
}

func init() {
	vmCmd.AddCommand(varVmStartCmd)
	varVmStartCmd.Flags().BoolVar(&startVmNoWait, "no-wait", false, "Do not wait for vm start to be complete")
}
