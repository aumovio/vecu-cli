/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"github.com/spf13/cobra"
)

var vecu string

var initCmd = &cobra.Command{
	Use:   "init devcontainer <devcontainer-config> | device <deviceConfig>| device -vecu <vecuName>",
	Short: "Initialize default devspace config",
	Long: `Initializes default devspace configuration file.

Creates a devspace configuration file based on one of the following inputs:
- a devcontainer configuration,
- a predefined device configuration, or
- a specific vECU name by using the --vecu flag.`,

	Example: `vecu devspace init devcontainer dev_linux_ad_cockpit_hpc
vecu devspace init devcontainer --vecu <uid>-aux-vecu
vecu devspace init device ad_cockpit_hpc
vecu devspace init device --vecu <uid>-vecu`,
}

func init() {
	devspaceCmd.AddCommand(initCmd)
}
