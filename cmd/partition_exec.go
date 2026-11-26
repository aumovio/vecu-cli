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
	"github.com/aumovio/vecu-cli/internal/kubernetes"
	"github.com/spf13/cobra"
)

var interactive bool

var partitionExecCmd = &cobra.Command{
	Use:   "exec <vecuName> <partitionName> -- <command>",
	Short: "Execute a command in a vECU partition",
	Long: `Executes a command in a vECU partition.

By default, the command runs in non-interactive mode,
which captures the output and prints it after execution (ideal for CI/CD pipelines).

Use the --interactive (-i) flag to attach a TTY and stream input/output directly to your terminal,
similar to 'kubectl exec -it'. This is useful for debugging or running interactive shells in the partition.`,

	Example: `# Run a simple command in non-interactive mode (output captured and printed)
vecu partition exec <uid>-vecu bastion -- hostname

# Run an interactive shell in the partition (attach TTY)
vecu partition exec -i <uid>-vecu bastion -- bash

# Run an interactive command with flags (like kubectl exec -it)
vecu partition exec -i <uid>-vecu bastion -- top`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.ArgsLenAtDash() != 2 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly two arguments, got %d", len(args))
		}
		vecuName := args[0]
		partitionName := args[1]

		/*
			The command to execute is everything after the "--" argument
			It is inspired by the kubectl exec command
			Source: https://github.com/kubernetes/kubectl/blob/1fe7110fa9abc3ddabc5ced0b02968437ac4c3d4/pkg/cmd/exec/exec.go#L204
		*/
		command := args[cmd.ArgsLenAtDash():]

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		ctx := context.Background()

		vecuId, err := c.GetVecuId(ctx, vecuName)
		if err != nil {
			return err
		}

		pod, err := kubernetes.GetPod(ctx, vecuName, vecuId, partitionName)
		if err != nil {
			return err
		}

		output, err := kubernetes.Exec(ctx, *pod, command, interactive)
		if err != nil {
			return err
		}

		if !interactive {
			fmt.Print(output)
		}

		return nil
	},
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return cobracompletion.GetVecuCompletionList(toComplete)
		} else if len(args) == 1 {
			return cobracompletion.GetPartitionCompletionList(args[0], toComplete)
		}
		return nil, cobra.ShellCompDirectiveNoFileComp
	},
}

func init() {
	partitionExecCmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "Run in interactive mode (attach TTY)")
	partitionCmd.AddCommand(partitionExecCmd)
}
