/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage project configuration",
	Long:  `Config command is used to set a new project URL, vizualize the current project and all configured projects.`,
}

func init() {
	rootCmd.AddCommand(configCmd)
}
