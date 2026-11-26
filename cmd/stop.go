/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"
)

var stopNoWait = false

type StopResult struct {
	vecuName string
	logs     []string
	err      error
}

// stopCmd represents the stop command
var stopCmd = &cobra.Command{
	Use:   "stop <vecuName>...",
	Short: "Stop one or more vECUs by name",
	Long:  `Stops one or more vECUs identified by their names.`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return cobracompletion.GetVecuCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		var wg sync.WaitGroup
		var errorMessages []string

		if len(args) == 0 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected at least one argument, got %d", len(args))
		}

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		ctx := context.Background()

		ch := make(chan StopResult, len(args))

		for _, vecuName := range args {
			wg.Add(1)
			go func(name string) {
				var logs []string

				defer wg.Done()

				fmt.Printf("STOP vECU: %s\n", name)

				_, err := c.StopVecu(ctx, name)
				if err != nil {
					logs = append(logs, ("❌ STOP request failed"))
					ch <- StopResult{name, logs, err}
					return
				}

				stopRequestedMessage := "✅ STOP requested"
				if len(args) >= 2 {
					logs = append(logs, stopRequestedMessage)
				} else {
					fmt.Println(stopRequestedMessage)
				}

				if stopNoWait {
					ch <- StopResult{name, logs, nil}
					return
				}

				s := spinner.New(
					spinner.CharSets[11],
					100*time.Millisecond,
					spinner.WithColor("blue"),
					spinner.WithSuffix(" STOP in progress..."),
				)
				s.Start()
				defer s.Stop()

				err = c.PollForVecuState(ctx, name, "INACTIVE", func(msg string) {
					if len(args) >= 2 {
						s.Suffix = fmt.Sprintf("  %s: %s", name, msg)
					} else {
						s.Suffix = fmt.Sprintf("  %s", msg)
					}
				})

				if err != nil {
					logs = append(logs, ("❌ STOP failed"))
					ch <- StopResult{name, logs, err}
				} else {
					logs = append(logs, "✅ STOP successful")
					ch <- StopResult{name, logs, nil}
				}
			}(vecuName)
		}

		wg.Wait()
		close(ch)

		for result := range ch {
			if len(args) >= 2 {
				fmt.Printf("\nvECU: %s\n", result.vecuName)
			}
			for _, line := range result.logs {
				fmt.Println(line)
			}
			if result.err != nil {
				if len(args) >= 2 {
					errorMessages = append(errorMessages, fmt.Sprintf("❌ %s: %s", result.vecuName, result.err.Error()))
				} else {
					errorMessages = append(errorMessages, result.err.Error())
				}
			}
		}

		errResultMessage := ""
		if len(errorMessages) > 0 {
			for i, errMessage := range errorMessages {
				if i == 0 {
					errResultMessage += errMessage
				} else {
					errResultMessage += "; " + errMessage
				}
			}
			return errors.New(errResultMessage)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(stopCmd)
	stopCmd.Flags().BoolVar(&stopNoWait, "no-wait", false, "Do not wait for vecu stop to be complete")
}
