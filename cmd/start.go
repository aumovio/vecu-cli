/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"
)

var startNoWait = false

// startCmd represents the start command
var startCmd = &cobra.Command{
	Use:   "start <vecuName>",
	Short: "Start a vECU by name",
	Long:  `Starts one vECU identified by name.`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVecuCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
		}
		vecuName := args[0]

		fmt.Printf("START vECU: %s\n", vecuName)

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		ctx := context.Background()

		_, err = c.StartVecu(ctx, vecuName)

		if err != nil {
			return err
		}

		fmt.Println("✅ START requested")

		if startNoWait {
			return nil
		}

		s := spinner.New(
			spinner.CharSets[11],
			100*time.Millisecond,
			spinner.WithColor("blue"),
			spinner.WithSuffix(" START in progress..."),
			spinner.WithFinalMSG("✅ START successful\n"),
		)

		s.Start()
		defer s.Stop()

		err = c.PollForVecuState(ctx, vecuName, "ACTIVE", func(msg string) {
			s.Suffix = fmt.Sprintf("  %s", msg)
		})

		if err != nil {
			s.FinalMSG = "❌ START failed\n"
			return err
		}

		s.Stop()

		estimatedStop, err := c.GetVecuEstimatedStop(ctx, vecuName)
		if err != nil {
			return err
		}
		estimatedStopStr := convertVecuEstimatedStopTimeOrShowDefault(estimatedStop)
		if estimatedStopStr != "" {
			fmt.Printf("🕒 Automatic vECU STOP scheduled at: %s\n", estimatedStopStr)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
	startCmd.Flags().BoolVar(&startNoWait, "no-wait", false, "Do not wait for vecu start to be complete")
}
