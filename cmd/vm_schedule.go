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

var scheduleTask string
var vmScheduleTime string

var vmScheduleTasks = []api.VmTaskParameter{
	api.VmTaskParameterStart,
	api.VmTaskParameterStop,
	api.VmTaskParameterExtend,
	api.VmTaskParameterCancel,
}

// vmScheduleCmd represents the vm schedule command
var vmScheduleCmd = &cobra.Command{
	Use:   "schedule <vmName>",
	Short: "Schedule a task for an EC2 Windows VM",
	Long: `Schedules a task for the specified EC2 Windows virtual machine.

Tasks:
  start   - Schedule the VM to start at a specific time or on a recurring schedule
  stop    - Schedule the VM to stop at a specific time or on a recurring schedule
  extend  - Schedule the VM to extend the current automatic stop by a delta duration
  cancel  - Cancel all pending scheduled tasks for the VM

Time format for --time:
  in:<duration>          - relative from now          (e.g. in:30m, in:2h)
  at:<datetime>          - absolute ISO date/time     (e.g. at:2025-10-17T08:00)
  every:<period>@<time>  - recurring schedule         (e.g. every:1d@09:00)

  Note: 'every' is only supported for start and stop.
  For 'extend', --time must be a delta duration (e.g. 5m, 2h).
  For 'cancel', --time must not be provided.`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVmCompletionList(toComplete)
	},
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return vmScheduleUsageError(cmd, "expected exactly one argument, got %d", len(args))
		}

		if !isValidVmScheduleTask(scheduleTask) {
			return vmScheduleUsageError(cmd, "invalid value for --task: %q (allowed: %s)", scheduleTask, allowedVmScheduleTasksText())
		}

		switch scheduleTask {
		case string(api.VmTaskParameterStart), string(api.VmTaskParameterStop):
			if vmScheduleTime == "" {
				return vmScheduleUsageError(cmd, "--time is required when --task is %q", scheduleTask)
			}
			if !strings.HasPrefix(vmScheduleTime, "in:") && !strings.HasPrefix(vmScheduleTime, "at:") && !strings.HasPrefix(vmScheduleTime, "every:") {
				return vmScheduleUsageError(cmd, "--time must use format in:<duration>, at:<datetime>, or every:<period>@<time> when --task is %q", scheduleTask)
			}
		case string(api.VmTaskParameterExtend):
			if vmScheduleTime == "" {
				return vmScheduleUsageError(cmd, "--time is required when --task is %q", scheduleTask)
			}
			if strings.HasPrefix(vmScheduleTime, "in:") ||
				strings.HasPrefix(vmScheduleTime, "at:") ||
				strings.HasPrefix(vmScheduleTime, "every:") {
				return vmScheduleUsageError(cmd, "--time must use delta format like 5m or 2h when --task is %q", scheduleTask)
			}
		case string(api.VmTaskParameterCancel):
			if vmScheduleTime != "" {
				return vmScheduleUsageError(cmd, "--time must not be provided when --task is %q", scheduleTask)
			}
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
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

		task := api.VmTaskParameter(scheduleTask)
		var timeParam *api.VmTimeParameter

		if vmScheduleTime != "" {
			t := api.VmTimeParameter(vmScheduleTime)
			timeParam = &t
		}

		_, err = c.ScheduleVm(ctx, vmName, task, timeParam)
		if err != nil {
			return err
		}

		fmt.Printf("✅ VM SCHEDULE (%s) requested\n", scheduleTask)
		return nil
	},
}

func vmScheduleUsageError(cmd *cobra.Command, format string, args ...interface{}) error {
	if err := cmd.Usage(); err != nil {
		return err
	}
	return fmt.Errorf(format, args...)
}

func isValidVmScheduleTask(value string) bool {
	for _, scheduleTask := range vmScheduleTasks {
		if value == string(scheduleTask) {
			return true
		}
	}
	return false
}

func allowedVmScheduleTasksText() string {
	values := make([]string, 0, len(vmScheduleTasks))
	for _, scheduleTask := range vmScheduleTasks {
		values = append(values, string(scheduleTask))
	}
	return strings.Join(values, ", ")
}

func filterVmSchedulePrefix(values []string, toComplete string) []string {
	matches := make([]string, 0, len(values))
	for _, value := range values {
		if strings.HasPrefix(value, toComplete) {
			matches = append(matches, value)
		}
	}
	return matches
}

func vmScheduleTaskCompletionValues() []string {
	values := make([]string, 0, len(vmScheduleTasks))
	for _, scheduleTask := range vmScheduleTasks {
		values = append(values, string(scheduleTask))
	}
	return values
}

func init() {
	vmCmd.AddCommand(vmScheduleCmd)

	vmScheduleCmd.Flags().StringVar(&scheduleTask, "task", "", "Task to schedule: start, stop, extend, cancel (required)")
	vmScheduleCmd.Flags().StringVar(&vmScheduleTime, "time", "", "Schedule time (e.g. in:30m, at:2025-10-17T08:00) or delta for extend (e.g. 30m, 2h)")

	cobra.CheckErr(vmScheduleCmd.MarkFlagRequired("task"))

	cobra.CheckErr(vmScheduleCmd.RegisterFlagCompletionFunc("task", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return filterVmSchedulePrefix(vmScheduleTaskCompletionValues(), toComplete), cobra.ShellCompDirectiveNoFileComp
	}))

	cobra.CheckErr(vmScheduleCmd.RegisterFlagCompletionFunc("time", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		selectedTask, err := cmd.Flags().GetString("task")
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		switch selectedTask {
		case string(api.VmTaskParameterStart), string(api.VmTaskParameterStop):
			return filterVmSchedulePrefix([]string{"in:", "at:", "every:"}, toComplete), cobra.ShellCompDirectiveNoFileComp
		case string(api.VmTaskParameterExtend):
			return filterVmSchedulePrefix([]string{"5m", "30m", "2h"}, toComplete), cobra.ShellCompDirectiveNoFileComp
		case string(api.VmTaskParameterCancel):
			return nil, cobra.ShellCompDirectiveNoFileComp
		default:
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
	}))
}
