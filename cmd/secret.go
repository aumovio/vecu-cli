/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import "github.com/spf13/cobra"

var secretCmd = &cobra.Command{
	Use:   "secret",
	Short: "Manage registry secrets",
	Long:  `Manage registry secrets used for image pulls.`,
}

func init() {
	rootCmd.AddCommand(secretCmd)
}
