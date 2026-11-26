/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"
)

var stopPartitionNoWait = false

var partitionStopCmd = &cobra.Command{
	Use:   "stop <vecuName> <partitionName>",
	Short: "Stop a partition of a vECU",
	Long: `Stops a partition of a vECU identified by name.

This stops a single partition without affecting the vECU.
It can be used in combination with the 'vecu partition start' subcommand.
The command waits until the partition is in SUCCEEDED state.
If you don't want to wait, use the '--no-wait' flag to return immediately.`,
	Example: `#stop partition 'licoos' of vECU 'my-vecu'
vecu partition stop my-vecu licoos

#stop partition 'licoos' of vECU 'my-vecu' without waiting for it to be in succeeded state
vecu partition stop my-vecu licoos --no-wait`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 2 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("invalid number of arguments, expected 2 but got %v", len(args))
		}
		vecuName := args[0]
		partitionName := args[1]

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}
		ctx := context.Background()

		vecuPartitions, err := c.GetVecuPartitions(ctx, vecuName)
		if err != nil {
			return err
		}
		for _, partition := range vecuPartitions {
			if partition.PartitionName == partitionName {
				_, err := c.StopVecuPartition(ctx, vecuName, partitionName)
				if err != nil {
					return err
				}
				fmt.Printf("✅ STOP partition %s of vECU %s requested\n", partitionName, vecuName)
				if stopPartitionNoWait {
					return nil
				}
				s := spinner.New(
					spinner.CharSets[11],
					100*time.Millisecond,
					spinner.WithColor("blue"),
					spinner.WithSuffix(" STOP in progress..."),
					spinner.WithFinalMSG("✅ STOP partition successful\n"),
				)
				s.Start()
				defer s.Stop()

				err = c.PollForVecuPartitionState(ctx, vecuName, partitionName, "SUCCEEDED", func(msg string) {
					s.Suffix = fmt.Sprintf("  %s", msg)
				})

				if err != nil {
					s.FinalMSG = "❌ STOP partition failed\n"
					return err
				}

				return nil
			}
		}
		return fmt.Errorf("partition %s not found in vECU %s", partitionName, vecuName)

	},
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {

		if len(args) == 0 {
			return cobracompletion.GetVecuCompletionList(toComplete)
		} else if len(args) == 1 {
			return cobracompletion.GetPartitionCompletionList(args[0], toComplete)
		}

		return nil, cobra.ShellCompDirectiveNoFileComp
	},
}

func init() {
	partitionCmd.AddCommand(partitionStopCmd)
	partitionStopCmd.Flags().BoolVar(&stopPartitionNoWait, "no-wait", false, "Do not wait for vecu partition stop to be complete")
}
