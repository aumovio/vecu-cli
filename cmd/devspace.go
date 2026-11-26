/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"github.com/spf13/cobra"
)

var devspaceCmd = &cobra.Command{
	Use:   "devspace",
	Short: "Initialize and launch DevSpace",
	Long:  `Initializes a devspace configuration file and launches 'devspace dev' command.`,
}

func init() {
	rootCmd.AddCommand(devspaceCmd)
}
