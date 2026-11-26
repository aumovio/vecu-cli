/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// vmCmd represents the vm command
var vmCmd = &cobra.Command{
	Use:   "vm",
	Short: "Interact with EC2 Windows VMs",
	Long:  `The 'vm' command provides tools for managing EC2 Windows virtual machines, including generating RDP files, retrieving instance IDs, listing, starting, and stopping instances.`,
}

func init() {
	rootCmd.AddCommand(vmCmd)
}
