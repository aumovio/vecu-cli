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

var restartPartitionNoWait = false

var partitionRestartCmd = &cobra.Command{
	Use:   "restart <vecuName> <partitionName>",
	Short: "Restart a partition of a vECU",
	Long: `Restarts a partition of a vECU identified by name.

This triggers a graceful stop followed by an automatic start of the partition
as a single background task. The command waits until the partition is back in
RUNNING state and the vECU is in ACTIVE state.
If you don't want to wait, use the '--no-wait' flag to return immediately.`,
	Example: `#restart partition 'licoos' of vECU 'my-vecu'
vecu partition restart my-vecu licoos

#restart partition 'licoos' of vECU 'my-vecu' without waiting for it to be in running state
vecu partition restart my-vecu licoos --no-wait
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
				_, err := c.RestartVecuPartition(ctx, vecuName, partitionName)
				if err != nil {
					return err
				}
				fmt.Printf("✅ RESTART partition %s of vECU %s requested\n", partitionName, vecuName)
				if restartPartitionNoWait {
					return nil
				}
				s := spinner.New(
					spinner.CharSets[11],
					100*time.Millisecond,
					spinner.WithColor("blue"),
					spinner.WithSuffix(" RESTART in progress..."),
					spinner.WithFinalMSG("✅ RESTART partition successful\n"),
				)
				s.Start()
				defer s.Stop()

				err = c.PollForVecuPartitionState(ctx, vecuName, partitionName, "RUNNING", func(msg string) {
					s.Suffix = fmt.Sprintf("  %s", msg)
				})
				if err != nil {
					s.FinalMSG = "❌ RESTART partition failed\n"
					return err
				}

				err = c.PollForVecuState(ctx, vecuName, "ACTIVE", func(msg string) {
					s.Suffix = fmt.Sprintf("  %s", msg)
				})
				if err != nil {
					s.FinalMSG = "❌ RESTART failed\n"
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
	partitionCmd.AddCommand(partitionRestartCmd)
	partitionRestartCmd.Flags().BoolVar(&restartPartitionNoWait, "no-wait", false, "Do not wait for vecu partition restart to be complete")
}
