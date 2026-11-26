/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"
)

var deleteNoWait = false
var forceDelete = false

func pollForVecuDeletion(ctx context.Context, c apiclient.ApiClient, vecuName string) error {
	s := spinner.New(
		spinner.CharSets[11],
		100*time.Millisecond,
		spinner.WithColor("red"),
		spinner.WithSuffix(fmt.Sprintf(" DELETE of vecu %s in progress...", vecuName)),
		spinner.WithFinalMSG(fmt.Sprintf("✅ DELETE successful for vecu %v\n", vecuName)),
	)
	s.Start()
	defer s.Stop()
	err := c.PollForVecuDisappeared(ctx, vecuName)
	if err != nil {
		s.Suffix = fmt.Sprintf("❌ failed waiting for DELETE vecu %v to complete\n", vecuName)
		return err
	}
	return nil
}

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete <vecuName>...",
	Short: "Delete one or more vECUs by name",
	Long:  `Deletes one or more vECUs identified by their names.`,
	RunE: func(cmd *cobra.Command, args []string) error {

		if len(args) == 0 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected a mandatory parameter <vecuName>")
		}

		vecuNames := args

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		fmt.Printf("DELETE vECU(s): %v\n", vecuNames)

		ctx := context.Background()
		if len(vecuNames) > 1 {
			if forceDelete {
				return fmt.Errorf("force deletion of multiple vecus unsupported")
			}

			respList, err := c.BulkDeleteVecu(ctx, vecuNames)
			if err != nil {
				return err
			}

			fmt.Println("✅ DELETE requested")

			errorOccurred := false
			for _, response := range *respList {
				if *response.StatusCode != http.StatusAccepted {
					fmt.Printf("❌ %s: %s\n", *response.DisplayName, *response.Message)
					errorOccurred = true
				} else {
					if deleteNoWait {
						continue
					} else {
						vecuName := *response.DisplayName
						err = pollForVecuDeletion(ctx, *c, vecuName)
						if err != nil {
							fmt.Println(err.Error())
							errorOccurred = true
						}
					}
				}
			}
			if errorOccurred {
				return fmt.Errorf("errors occurred during deletion")
			}
		} else {
			vecuName := vecuNames[0]
			vecu, err := c.DeleteVecu(ctx, vecuName, forceDelete)
			if err != nil {
				return err
			}

			fmt.Println("✅ DELETE requested")

			if deleteNoWait {
				return nil
			}

			err = pollForVecuDeletion(ctx, *c, *vecu.DisplayName)

			if err != nil {
				return err
			}
		}
		return nil
	},
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return cobracompletion.GetVecuCompletionList(toComplete)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().BoolVar(&deleteNoWait, "no-wait", false, "Do not wait for vecu deletion to be complete")
	deleteCmd.Flags().BoolVarP(&forceDelete, "force", "f", false, "Force deletion of given vecu")
}
