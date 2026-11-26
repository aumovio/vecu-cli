/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// partitionCmd represents the partition command
var partitionCmd = &cobra.Command{
	Use:   "partition",
	Short: "Manage vECU partitions",
	Long:  `Provides subcommands to start, stop, list partitions, execute commands within a partition, and show partition logs for a vECU.`,
}

func init() {
	rootCmd.AddCommand(partitionCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// partitionCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// partitionCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
