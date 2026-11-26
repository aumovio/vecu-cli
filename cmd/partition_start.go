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

var startPartitionNoWait = false

var partitionStartCmd = &cobra.Command{
	Use:   "start <vecuName> <partitionName>",
	Short: "Start a partition of a vECU",
	Long: `Starts a partition of a vECU identified by name.

This starts/restarts a single partition without affecting the vECU.
It can be used in combination with the 'vecu partition stop' subcommand.
It is not designed to be used when two or more partitions are stopped.
In that situation, stop the vECU, then start it again.
If the partition has started, but there is the error "START failed", just start the vECU.
The command waits until the partition is in RUNNING state and the vECU is in ACTIVE state.
If you don't want to wait, use the '--no-wait' flag to return immediately.`,
	Example: `#start partition 'licoos' of vECU 'my-vecu'
vecu partition start my-vecu licoos

#start partition 'licoos' of vECU 'my-vecu' without waiting for it to be in running state
vecu partition start my-vecu licoos --no-wait
	`,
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
				_, err := c.StartVecuPartition(ctx, vecuName, partitionName)
				if err != nil {
					return err
				}
				fmt.Printf("✅ START partition %s of vECU %s requested\n", partitionName, vecuName)
				if startPartitionNoWait {
					return nil
				}
				s := spinner.New(
					spinner.CharSets[11],
					100*time.Millisecond,
					spinner.WithColor("blue"),
					spinner.WithSuffix(" START in progress..."),
					spinner.WithFinalMSG("✅ START partition successful\n"),
				)
				s.Start()
				defer s.Stop()

				err = c.PollForVecuPartitionState(ctx, vecuName, partitionName, "RUNNING", func(msg string) {
					s.Suffix = fmt.Sprintf("  %s", msg)
				})
				if err != nil {
					s.FinalMSG = "❌ START partition failed\n"
					return err
				}

				err = c.PollForVecuState(ctx, vecuName, "ACTIVE", func(msg string) {
					s.Suffix = fmt.Sprintf("  %s", msg)
				})
				if err != nil {
					s.FinalMSG = "❌ START failed\n"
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
	partitionCmd.AddCommand(partitionStartCmd)
	partitionStartCmd.Flags().BoolVar(&startPartitionNoWait, "no-wait", false, "Do not wait for vecu partition start to be complete")
}
