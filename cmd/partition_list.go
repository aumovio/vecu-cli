/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// partitionListCmd represents the partitionList command
var partitionListCmd = &cobra.Command{
	Use:   "list <vecuName>",
	Short: "List vECU partitions",
	Long:  `Lists partitions and its states of a vECU identified by name.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("invalid number of arguments, expected 1 but got %v", len(args))
		}
		vecuName := args[0]

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		vecuPartitions, err := c.GetVecuPartitions(context.Background(), vecuName)
		if err != nil {
			return err
		}
		return printPartitionList(vecuPartitions)

	},
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {

		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		return cobracompletion.GetVecuCompletionList(toComplete)
	},
}

func init() {
	partitionCmd.AddCommand(partitionListCmd)
}

func printPartitionList(vecuPartitions []api.DevicePartition) error {

	const partitionFormat = "%-25v %-25v %-5v\n"

	fmt.Printf(partitionFormat, "PARTITION", "TYPE", "STATE")
	for _, partition := range vecuPartitions {
		partitionState, err := partition.K8sPodStatus.Discriminator()
		if err != nil {
			slog.Warn("Failed to get state", "ERROR", err)
			continue
		}

		fmt.Printf(partitionFormat, partition.PartitionName, partition.PartitionType, partitionState)
	}
	return nil
}
