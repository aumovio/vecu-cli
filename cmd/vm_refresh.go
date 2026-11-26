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

var refreshVmNoWait = false

// varVmRefreshCmd represents the vm refresh command
var varVmRefreshCmd = &cobra.Command{
	Use:   "refresh <vmName>",
	Short: "Refresh an EC2 Windows VM by name",
	Long: `Refreshes the EC2 Windows virtual machine with the specified name that was created in the project. 
This command should be used only when the VM is in the running state and there are connectivity issues.`,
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

		fmt.Printf("REFRESH VM: %s\n", vmName)

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		ctx := context.Background()

		_, err = c.RefreshVm(ctx, vmName)

		if err != nil {
			return err
		}

		fmt.Println("✅ VM REFRESH requested")

		if refreshVmNoWait {
			return nil
		}

		s := spinner.New(
			spinner.CharSets[11],
			100*time.Millisecond,
			spinner.WithColor("blue"),
			spinner.WithSuffix(" REFRESH in progress.."),
			spinner.WithFinalMSG("✅ VM REFRESH successful\n"),
		)

		s.Start()
		defer s.Stop()

		err = c.PollForVmState(ctx, vmName, []api.VMStatus{api.VMStatusRunning, api.VMStatusStopped}, func(msg string) {
			s.Suffix = fmt.Sprintf("  VM Status: %s", msg)
		})

		if err != nil {
			s.FinalMSG = "❌ VM REFRESH failed\n"
			return err
		}

		return nil
	},
}

func init() {
	vmCmd.AddCommand(varVmRefreshCmd)
	varVmRefreshCmd.Flags().BoolVar(&refreshVmNoWait, "no-wait", false, "Do not wait for vm refresh to be complete")
}
