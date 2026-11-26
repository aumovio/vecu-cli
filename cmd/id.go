/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// idCmd represents the id command
var idCmd = &cobra.Command{
	Use:   "id <vecuName>",
	Short: "Retrieve the ID of a vECU by name",
	Long:  `Retrieves the ID of a vECU, which is required for interacting with kubernetes directly.`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {

		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		return cobracompletion.GetVecuCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected a mandatory parameter <vecuName>")
		}
		vecuName := args[0]

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		vecuId, err := c.GetVecuId(context.Background(), vecuName)

		if err != nil {
			return err
		}

		fmt.Println(vecuId)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(idCmd)
}
