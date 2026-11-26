/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// vmConfigCmd represents the vmconfig command
var vmConfigCmd = &cobra.Command{
	Use:   "vmconfig",
	Short: "Manage VM configurations",
	Long:  `The 'vmconfig' command provides tools for managing EC2 Windows virtual machines configurations, including creating configs, updating configs, listing and deleting configs.`,
}

func init() {
	rootCmd.AddCommand(vmConfigCmd)
}
