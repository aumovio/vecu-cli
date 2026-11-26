/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var vmProtectTask string
var vmProtectTime string

var vmProtectTasks = []api.VmTaskParameter{
	api.VmTaskParameterEnable,
	api.VmTaskParameterDisable,
}

// vmProtectCmd represents the vm protect command
var vmProtectCmd = &cobra.Command{
	Use:   "protect <vmName>",
	Short: "Enable or disable VM termination protection",
	Long: `Enable or disable termination protection for the specified EC2 virtual machine.
Tasks:
  enable   - Enable VM termination protection
	disable  - Disable VM termination protection

Optional time format for --time:
	in:<duration>          - relative from now      (e.g. in:30m, in:2h)
	at:<datetime>          - absolute ISO date/time (e.g. at:2025-10-17T08:00)
	every:<period>@<time>  - recurring schedule     (e.g. every:1d@09:00)`,
	Example: `vecu vm protect my-vm --task enable                            // enable termination protection now
vecu vm protect my-vm --task disable                           // disable termination protection now
vecu vm protect my-vm --task disable --time in:30m            // disable protection in 30 minutes
vecu vm protect my-vm --task enable --time at:2025-10-17T08:00 // enable protection at a specific time`,

	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVmCompletionList(toComplete)
	},
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return vmProtectUsageError(cmd, "expected exactly one argument, got %d", len(args))
		}

		if !isValidVmProtectTask(vmProtectTask) {
			return vmProtectUsageError(cmd, "invalid value for --task: %q (allowed: %s)", vmProtectTask, allowedVmProtectTasksText())
		}

		if vmProtectTime != "" &&
			!strings.HasPrefix(vmProtectTime, "in:") &&
			!strings.HasPrefix(vmProtectTime, "at:") &&
			!strings.HasPrefix(vmProtectTime, "every:") {
			return vmProtectUsageError(cmd, "--time must use format in:<duration>, at:<datetime>, or every:<period>@<time>")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
		}

		vmName := args[0]

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		ctx := context.Background()
		task := api.VmTaskParameter(vmProtectTask)
		var timeParam *api.VmTimeParameter

		if vmProtectTime != "" {
			t := api.VmTimeParameter(vmProtectTime)
			timeParam = &t
		}

		_, err = c.ProtectVm(ctx, vmName, task, timeParam)
		if err != nil {
			return err
		}

		fmt.Printf("✅ VM PROTECT (%s) requested\n", vmProtectTask)
		return nil
	},
}

func vmProtectUsageError(cmd *cobra.Command, format string, args ...interface{}) error {
	if err := cmd.Usage(); err != nil {
		return err
	}
	return fmt.Errorf(format, args...)
}

func isValidVmProtectTask(value string) bool {
	for _, protectTask := range vmProtectTasks {
		if value == string(protectTask) {
			return true
		}
	}
	return false
}

func allowedVmProtectTasksText() string {
	values := make([]string, 0, len(vmProtectTasks))
	for _, protectTask := range vmProtectTasks {
		values = append(values, string(protectTask))
	}
	return strings.Join(values, ", ")
}

func filterVmProtectPrefix(values []string, toComplete string) []string {
	matches := make([]string, 0, len(values))
	for _, value := range values {
		if strings.HasPrefix(value, toComplete) {
			matches = append(matches, value)
		}
	}
	return matches
}

func vmProtectTaskCompletionValues() []string {
	values := make([]string, 0, len(vmProtectTasks))
	for _, protectTask := range vmProtectTasks {
		values = append(values, string(protectTask))
	}
	return values
}

func init() {
	vmCmd.AddCommand(vmProtectCmd)

	vmProtectCmd.Flags().StringVar(&vmProtectTask, "task", "", "Protection task: enable, disable (required)")
	vmProtectCmd.Flags().StringVar(&vmProtectTime, "time", "", "Optional time parameter (e.g. in:30m, at:2025-10-17T08:00)")

	cobra.CheckErr(vmProtectCmd.MarkFlagRequired("task"))

	cobra.CheckErr(vmProtectCmd.RegisterFlagCompletionFunc("task", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return filterVmProtectPrefix(vmProtectTaskCompletionValues(), toComplete), cobra.ShellCompDirectiveNoFileComp
	}))

	cobra.CheckErr(vmProtectCmd.RegisterFlagCompletionFunc("time", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return filterVmProtectPrefix([]string{"in:", "at:", "every:"}, toComplete), cobra.ShellCompDirectiveNoFileComp
	}))
}
