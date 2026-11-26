/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var version = "unreleased"
var clientonly = false

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show the client and server version",
	Long: `Displays the version for client and server.

By default, the command shows the version for both client and server.
To show only the client version, use the --client flag.`,
	Example: `vecu version			// (default) shows both client and server version
vecu version --client		// shows only client version`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("Cli Version: %v\n", version)
		if clientonly {
			return nil
		}

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			fmt.Println("Backend Version: unavailable (no project configured)")
			fmt.Println("VecuCreator Version: unavailable (no project configured)")
			return nil
		}

		c, err := apiclient.New(serverUrl)
		if err != nil {
			fmt.Printf("Backend Version: unavailable (%v)\n", err)
			fmt.Printf("VecuCreator Version: unavailable (%v)\n", err)
			return nil
		}

		versionInfo, err := c.GetV1Versioninfo(context.Background())
		if err != nil {
			fmt.Printf("Backend Version: unavailable (%v)\n", err)
			fmt.Printf("VecuCreator Version: unavailable (%v)\n", err)
			return nil
		}
		if versionInfo.Backendversion != nil && *versionInfo.Backendversion != "" {
			fmt.Printf("Backend Version: %s\n", *versionInfo.Backendversion)
		} else {
			fmt.Println("Backend Version: unavailable (empty response)")
		}
		if versionInfo.Vecucreatorversion != nil && *versionInfo.Vecucreatorversion != "" {
			fmt.Printf("VecuCreator Version: %s\n", *versionInfo.Vecucreatorversion)
		} else {
			fmt.Println("VecuCreator Version: unavailable (empty response)")
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
	versionCmd.Flags().BoolVar(&clientonly, "client", false, "show client version only")
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// versionCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// versionCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
