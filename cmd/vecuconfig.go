/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// releaseCmd represents the release command
var vecuconfigCmd = &cobra.Command{
	Use:   "vecuconfig",
	Short: "Manage vECU configurations",
	Long:  `Manages vECU configurations by providing commands to create, list, get, and delete configurations.`,
}

func init() {
	rootCmd.AddCommand(vecuconfigCmd)
}
