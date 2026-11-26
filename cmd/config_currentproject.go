/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// currentProjectCmd represents the currentProject command
var configCurrentProjectCmd = &cobra.Command{
	Use:   "current-project",
	Short: "Show the current project",
	Long:  `Shows the current project that is set in the configuration file.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return err
		}
		err = cfg.PrintCurrentProject()
		if err != nil {
			return err
		}
		return nil
	},
}

func init() {
	configCmd.AddCommand(configCurrentProjectCmd)
}
