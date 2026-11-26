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

var task string
var scheduleTime string

var scheduleTasks = []api.TaskType{
	api.TaskTypeStart,
	api.TaskTypeStop,
	api.TaskTypeExtend,
	api.TaskTypeCancel,
}

var scheduleCmd = &cobra.Command{
	Use:   "schedule <vecuName>",
	Short: "Manage scheduled tasks for a vECU by name",
	Long: `Manage scheduled tasks for a vECU identified by name.
start: Schedule an automatic start at a given time or interval.
stop: Schedule an automatic stop at a given time or interval.
extend: Schedule to extend the current automatic stop by a delta duration.
cancel: cancel any previously scheduled start or stop tasks for this vECU.`,
	Example: `# Schedule an automatic start in 1 minute
vecu schedule uif56936 --task start --time in:1m
# Schedule an automatic start/stop at specific date time
vecu schedule uif56936 --task stop --time at:2026-02-09T14:10:00
# Schedule an automatic start every 30 minutes
vecu schedule uif56936 --task start --time every:30m
# Extend an automatic stop by 5 minutes
vecu schedule uif56936 --task extend --time 5m
# Cancel any scheduled start/stop for this vECU
vecu schedule uif56936 --task cancel`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVecuCompletionList(toComplete)
	},
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return usageError(cmd, "expected exactly one argument, got %d", len(args))
		}

		if !isValidScheduleTask(task) {
			return usageError(cmd, "invalid value for --task: %q (allowed: %s)", task, allowedScheduleTasksText())
		}

		switch task {
		case string(api.TaskTypeStart), string(api.TaskTypeStop):
			if scheduleTime == "" {
				return usageError(cmd, "--time is required when --task is %q", task)
			}
			if !strings.HasPrefix(scheduleTime, "in:") &&
				!strings.HasPrefix(scheduleTime, "at:") &&
				!strings.HasPrefix(scheduleTime, "every:") {
				return usageError(cmd, "--time must use format in:<duration>, at:<datetime>, or every:<duration> when --task is %q", task)
			}
		case string(api.TaskTypeExtend):
			if scheduleTime == "" {
				return usageError(cmd, "--time is required when --task is %q", task)
			}
			if strings.HasPrefix(scheduleTime, "in:") ||
				strings.HasPrefix(scheduleTime, "at:") ||
				strings.HasPrefix(scheduleTime, "every:") {
				return usageError(cmd, "--time must use delta format like 5m or 2h when --task is %q", task)
			}
		case string(api.TaskTypeCancel):
			if scheduleTime != "" {
				return usageError(cmd, "--time must not be provided when --task is %q", task)
			}
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		vecuName := args[0]

		serverURL, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverURL)
		if err != nil {
			return err
		}

		ctx := context.Background()

		taskParam := api.VecuTaskParameter(task)
		var timeParam *api.VecuTimeParameter

		if scheduleTime != "" {
			t := api.VecuTimeParameter(scheduleTime)
			timeParam = &t
		}

		output, err := c.ScheduleVecu(
			ctx,
			vecuName,
			&taskParam,
			timeParam,
		)
		if err != nil {
			return err
		}

		for _, r := range output {
			if r.Message != nil {
				fmt.Println(*r.Message)
			}
		}

		fmt.Printf("✅ Schedule %s request sent for vECU %s\n", task, vecuName)

		return nil
	},
}

func usageError(cmd *cobra.Command, format string, args ...interface{}) error {
	if err := cmd.Usage(); err != nil {
		return err
	}
	return fmt.Errorf(format, args...)
}

func isValidScheduleTask(value string) bool {
	for _, scheduleTask := range scheduleTasks {
		if value == string(scheduleTask) {
			return true
		}
	}
	return false
}

func allowedScheduleTasksText() string {
	values := make([]string, 0, len(scheduleTasks))
	for _, scheduleTask := range scheduleTasks {
		values = append(values, string(scheduleTask))
	}
	return strings.Join(values, ", ")
}

func filterPrefix(values []string, toComplete string) []string {
	matches := make([]string, 0, len(values))
	for _, value := range values {
		if strings.HasPrefix(value, toComplete) {
			matches = append(matches, value)
		}
	}
	return matches
}

func scheduleTaskCompletionValues() []string {
	values := make([]string, 0, len(scheduleTasks))
	for _, scheduleTask := range scheduleTasks {
		values = append(values, string(scheduleTask))
	}
	return values
}

func init() {
	rootCmd.AddCommand(scheduleCmd)

	scheduleCmd.Flags().StringVar(&task, "task", "", "Name of the schedule task")
	scheduleCmd.Flags().StringVar(&scheduleTime, "time", "", "Scheduled time for start or stop")

	cobra.CheckErr(scheduleCmd.MarkFlagRequired("task"))

	cobra.CheckErr(scheduleCmd.RegisterFlagCompletionFunc("task", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return filterPrefix(scheduleTaskCompletionValues(), toComplete), cobra.ShellCompDirectiveNoFileComp
	}))

	cobra.CheckErr(scheduleCmd.RegisterFlagCompletionFunc("time", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		selectedTask, err := cmd.Flags().GetString("task")
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		switch selectedTask {
		case string(api.TaskTypeStart), string(api.TaskTypeStop):
			return filterPrefix([]string{"in:", "at:", "every:"}, toComplete), cobra.ShellCompDirectiveNoFileComp
		case string(api.TaskTypeExtend):
			return filterPrefix([]string{"5m", "30m", "2h"}, toComplete), cobra.ShellCompDirectiveNoFileComp
		case string(api.TaskTypeCancel):
			return nil, cobra.ShellCompDirectiveNoFileComp
		default:
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
	}))
}
