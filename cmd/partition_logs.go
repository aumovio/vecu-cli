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
	"github.com/aumovio/vecu-cli/internal/kubernetes"
	"github.com/spf13/cobra"
)

var follow bool = false

// partitionLogsCmd represents the partitionLogs command
var partitionLogsCmd = &cobra.Command{
	Use:   "logs <vecuName> <partitionName>",
	Short: "Show vECU partition logs",
	Long: `Shows logs for a specific vECU partition.
If used with -f flag continuous runtime logs will be shown.`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return cobracompletion.GetVecuCompletionList(toComplete)
		} else if len(args) == 1 {
			return cobracompletion.GetPartitionCompletionList(args[0], toComplete)
		}
		return nil, cobra.ShellCompDirectiveNoFileComp
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 2 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly two arguments, got %d", len(args))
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

		vecuId, err := c.GetVecuId(ctx, vecuName)

		if err != nil {
			return err
		}

		pod, err := kubernetes.GetPod(ctx, vecuName, vecuId, partitionName)

		if err != nil {
			return err
		}

		err = kubernetes.GetPodLogs(ctx, *pod, follow)

		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	partitionCmd.AddCommand(partitionLogsCmd)
	partitionLogsCmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow the logs")
}
