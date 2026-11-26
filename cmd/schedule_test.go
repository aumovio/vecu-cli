/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScheduleCommandMetadata(t *testing.T) {
	require.Equal(t, "schedule <vecuName>", scheduleCmd.Use)
	require.NotEmpty(t, scheduleCmd.Short)
	require.Contains(t, scheduleCmd.Long, "Manage scheduled tasks")
	require.Contains(t, scheduleCmd.Example, "vecu schedule")
}

func TestScheduleCommandIsWiredToRoot(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), scheduleCmd)
}

func TestScheduleCommandFlags(t *testing.T) {
	taskFlag := scheduleCmd.Flags().Lookup("task")
	require.NotNil(t, taskFlag)
	require.Equal(t, "", taskFlag.DefValue)

	timeFlag := scheduleCmd.Flags().Lookup("time")
	require.NotNil(t, timeFlag)
	require.Equal(t, "", timeFlag.DefValue)
}

func TestScheduleCommandPreRunEArgumentValidation(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		task    string
		time    string
		wantErr string
	}{
		{
			name:    "no arguments",
			args:    []string{},
			task:    "start",
			time:    "in:1m",
			wantErr: "expected exactly one argument, got 0",
		},
		{
			name:    "too many arguments",
			args:    []string{"vecu1", "vecu2"},
			task:    "start",
			time:    "in:1m",
			wantErr: "expected exactly one argument, got 2",
		},
		{
			name:    "invalid task value",
			args:    []string{"myvecu"},
			task:    "invalid",
			time:    "in:1m",
			wantErr: "invalid value for --task",
		},
		{
			name:    "start task without time",
			args:    []string{"myvecu"},
			task:    "start",
			time:    "",
			wantErr: "--time is required when --task is \"start\"",
		},
		{
			name:    "stop task without time",
			args:    []string{"myvecu"},
			task:    "stop",
			time:    "",
			wantErr: "--time is required when --task is \"stop\"",
		},
		{
			name:    "start task with invalid time format",
			args:    []string{"myvecu"},
			task:    "start",
			time:    "5m",
			wantErr: "--time must use format in:<duration>, at:<datetime>, or every:<duration>",
		},
		{
			name:    "stop task with invalid time format",
			args:    []string{"myvecu"},
			task:    "stop",
			time:    "2h",
			wantErr: "--time must use format in:<duration>, at:<datetime>, or every:<duration>",
		},
		{
			name:    "extend task without time",
			args:    []string{"myvecu"},
			task:    "extend",
			time:    "",
			wantErr: "--time is required when --task is \"extend\"",
		},
		{
			name:    "extend task with in: prefix",
			args:    []string{"myvecu"},
			task:    "extend",
			time:    "in:5m",
			wantErr: "--time must use delta format like 5m or 2h",
		},
		{
			name:    "extend task with at: prefix",
			args:    []string{"myvecu"},
			task:    "extend",
			time:    "at:2026-02-09T14:10:00",
			wantErr: "--time must use delta format like 5m or 2h",
		},
		{
			name:    "extend task with every: prefix",
			args:    []string{"myvecu"},
			task:    "extend",
			time:    "every:30m",
			wantErr: "--time must use delta format like 5m or 2h",
		},
		{
			name:    "cancel task with time provided",
			args:    []string{"myvecu"},
			task:    "cancel",
			time:    "in:5m",
			wantErr: "--time must not be provided when --task is \"cancel\"",
		},
		{
			name:    "valid start with in: prefix",
			args:    []string{"myvecu"},
			task:    "start",
			time:    "in:1m",
			wantErr: "",
		},
		{
			name:    "valid start with at: prefix",
			args:    []string{"myvecu"},
			task:    "start",
			time:    "at:2026-02-09T14:10:00",
			wantErr: "",
		},
		{
			name:    "valid start with every: prefix",
			args:    []string{"myvecu"},
			task:    "start",
			time:    "every:30m",
			wantErr: "",
		},
		{
			name:    "valid stop with in: prefix",
			args:    []string{"myvecu"},
			task:    "stop",
			time:    "in:10m",
			wantErr: "",
		},
		{
			name:    "valid extend with delta",
			args:    []string{"myvecu"},
			task:    "extend",
			time:    "5m",
			wantErr: "",
		},
		{
			name:    "valid cancel without time",
			args:    []string{"myvecu"},
			task:    "cancel",
			time:    "",
			wantErr: "",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Save and restore global flags
			origTask := task
			origTime := scheduleTime
			defer func() {
				task = origTask
				scheduleTime = origTime
			}()

			task = c.task
			scheduleTime = c.time

			err := scheduleCmd.PreRunE(scheduleCmd, c.args)
			if c.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), c.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsValidScheduleTask(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "start is valid", input: "start", want: true},
		{name: "stop is valid", input: "stop", want: true},
		{name: "extend is valid", input: "extend", want: true},
		{name: "cancel is valid", input: "cancel", want: true},
		{name: "empty is invalid", input: "", want: false},
		{name: "unknown is invalid", input: "restart", want: false},
		{name: "uppercase is invalid", input: "Start", want: false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, isValidScheduleTask(c.input))
		})
	}
}

func TestAllowedScheduleTasksText(t *testing.T) {
	result := allowedScheduleTasksText()
	assert.Contains(t, result, "start")
	assert.Contains(t, result, "stop")
	assert.Contains(t, result, "extend")
	assert.Contains(t, result, "cancel")
}

func TestFilterPrefix(t *testing.T) {
	cases := []struct {
		name       string
		values     []string
		toComplete string
		want       []string
	}{
		{
			name:       "matches prefix",
			values:     []string{"in:", "at:", "every:"},
			toComplete: "in",
			want:       []string{"in:"},
		},
		{
			name:       "matches multiple",
			values:     []string{"start", "stop", "extend"},
			toComplete: "st",
			want:       []string{"start", "stop"},
		},
		{
			name:       "no match",
			values:     []string{"start", "stop"},
			toComplete: "x",
			want:       []string{},
		},
		{
			name:       "empty prefix matches all",
			values:     []string{"a", "b", "c"},
			toComplete: "",
			want:       []string{"a", "b", "c"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := filterPrefix(c.values, c.toComplete)
			assert.Equal(t, c.want, result)
		})
	}
}

func TestScheduleTaskCompletionValues(t *testing.T) {
	values := scheduleTaskCompletionValues()
	assert.Contains(t, values, "start")
	assert.Contains(t, values, "stop")
	assert.Contains(t, values, "extend")
	assert.Contains(t, values, "cancel")
	assert.Len(t, values, 4)
}

func TestScheduleCommandValidArgsFunctionNoConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	completions, directive := scheduleCmd.ValidArgsFunction(scheduleCmd, []string{}, "ve")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestUsageErrorReturnsUsageFailure(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetUsageFunc(func(_ *cobra.Command) error { return errors.New("usage failed") })
	err := usageError(cmd, "expected exactly one argument, got %d", 0)
	require.EqualError(t, err, "usage failed")
}

func TestScheduleTaskFlagCompletion(t *testing.T) {
	completion, ok := scheduleCmd.GetFlagCompletionFunc("task")
	require.True(t, ok)

	completions, directive := completion(scheduleCmd, []string{}, "st")
	require.Equal(t, []string{"start", "stop"}, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestScheduleTimeFlagCompletionBranches(t *testing.T) {
	completion, ok := scheduleCmd.GetFlagCompletionFunc("time")
	require.True(t, ok)

	cmd := &cobra.Command{}
	cmd.Flags().String("task", "", "")

	require.NoError(t, cmd.Flags().Set("task", "start"))
	completions, directive := completion(cmd, []string{"vecu-1"}, "a")
	require.Equal(t, []string{"at:"}, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	require.NoError(t, cmd.Flags().Set("task", "extend"))
	completions, directive = completion(cmd, []string{"vecu-1"}, "3")
	require.Equal(t, []string{"30m"}, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	require.NoError(t, cmd.Flags().Set("task", "cancel"))
	completions, directive = completion(cmd, []string{"vecu-1"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	require.NoError(t, cmd.Flags().Set("task", "unknown"))
	completions, directive = completion(cmd, []string{"vecu-1"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)

	errCmd := &cobra.Command{}
	completions, directive = completion(errCmd, []string{"vecu-1"}, "")
	require.Nil(t, completions)
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestScheduleCommandRunENoConfigInScheduleFile(t *testing.T) {
	origTask := task
	origTime := scheduleTime
	t.Cleanup(func() {
		task = origTask
		scheduleTime = origTime
	})

	task = "start"
	scheduleTime = "in:1m"
	t.Setenv("HOME", t.TempDir())

	err := scheduleCmd.RunE(scheduleCmd, []string{"vecu-1"})
	require.EqualError(t, err, config.ErrNotConfigured.Error())
}

func TestScheduleCommandRunEApiClientCreationError(t *testing.T) {
	origTask := task
	origTime := scheduleTime
	t.Cleanup(func() {
		task = origTask
		scheduleTime = origTime
	})

	task = "start"
	scheduleTime = "in:1m"
	t.Setenv("HOME", t.TempDir())

	serverURL := "http://127.0.0.1/project/api"
	require.NoError(t, config.SaveConfig(&config.Config{CurrentProject: config.NewVecuProject(serverURL)}))
	authType := api.VSDVKEYCLOAK
	clientID := "vecu-cli"
	scope := "openid"
	emptyKeycloak := ""
	require.NoError(t, apiclient.UpdateAuthInfoInCache(serverURL, &api.ServiceInfoResponse{
		AuthType:    &authType,
		CliClientId: &clientID,
		KeycloakUrl: &emptyKeycloak,
		Scope:       &scope,
	}))

	err := scheduleCmd.RunE(scheduleCmd, []string{"vecu-1"})
	require.EqualError(t, err, "keycloak URL missing in service info")
}

func TestScheduleCommandRunEScheduleError(t *testing.T) {
	origTask := task
	origTime := scheduleTime
	t.Cleanup(func() {
		task = origTask
		scheduleTime = origTime
	})

	task = "start"
	scheduleTime = "in:1m"

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "schedule", r.URL.Query().Get("cmd"))
		require.Equal(t, "start", r.URL.Query().Get("task"))
		require.Equal(t, "in:1m", r.URL.Query().Get("time"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": "schedule failed"}))
	})
	startVecuAPI8443Server(t, mux)

	err := scheduleCmd.RunE(scheduleCmd, []string{"vecu-1"})
	require.EqualError(t, err, "schedule failed")
}

func TestScheduleCommandRunESuccessOutputBranches(t *testing.T) {
	origTask := task
	origTime := scheduleTime
	t.Cleanup(func() {
		task = origTask
		scheduleTime = origTime
	})

	task = "cancel"
	scheduleTime = ""

	setupDeleteCommandConfigAndAuth(t, "http://127.0.0.1/project/api")
	mux := http.NewServeMux()
	mux.HandleFunc("/project/api/v1/vecu/vecu-1", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "schedule", r.URL.Query().Get("cmd"))
		require.Equal(t, "cancel", r.URL.Query().Get("task"))
		require.Empty(t, r.URL.Query().Get("time"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMultiStatus)
		require.NoError(t, json.NewEncoder(w).Encode([]map[string]any{
			{"displayName": "vecu-1", "statusCode": 202, "vecuId": "id-1", "message": "queued"},
			{"displayName": "vecu-1", "statusCode": 202, "vecuId": "id-1"},
		}))
	})
	startVecuAPI8443Server(t, mux)

	output := captureStdout(t, func() {
		err := scheduleCmd.RunE(scheduleCmd, []string{"vecu-1"})
		require.NoError(t, err)
	})
	require.Contains(t, output, "queued")
	require.Contains(t, output, "✅ Schedule cancel request sent for vECU vecu-1")
}
