/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// configViewCmd represents the configView command
var configViewCmd = &cobra.Command{
	Use:   "view",
	Short: "View the current configuration",
	Long:  `Displays the current configuration of the vecu-cli.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()

		if err != nil {
			return err
		}
		err = cfg.PrintConfig()
		if err != nil {
			return err
		}
		return nil
	},
}

func init() {
	configCmd.AddCommand(configViewCmd)
}
