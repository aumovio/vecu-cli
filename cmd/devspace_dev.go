/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/aumovio/vecu-cli/internal/filesystem"
	"github.com/aumovio/vecu-cli/internal/kubernetes"
	"github.com/spf13/cobra"
)

var pipeline string

// devspacedevCmd represents the devspacedev command
var devspacedevCmd = &cobra.Command{
	Use:   "dev <vecuName>",
	Short: "Launch devspace dev for a vECU",
	Long:  `Launches DevSpace tool by running devspace dev command for a vECU identified by name.`,
	RunE: func(cmd *cobra.Command, args []string) error {

		devspaceBin := "vecu-devspace"
		vecuAuxNameParamFormat := "--var=AUX_NAME=%s"
		vecuIdParamFormat := "--var=VECU_ID=%s"

		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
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

		err = kubernetes.EnsureKubeConfigPresent()
		if err != nil {
			return err
		}

		path, err := exec.LookPath(devspaceBin)
		if err != nil {
			return err
		}

		devspaceCmd := exec.Command(path, "dev", "--pipeline", pipeline, fmt.Sprintf(vecuAuxNameParamFormat, vecuName), fmt.Sprintf(vecuIdParamFormat, vecuId))
		devspaceCmd.Stdout = cmd.OutOrStdout()
		devspaceCmd.Stderr = cmd.ErrOrStderr()
		devspaceCmd.Env = os.Environ()
		devspaceCmd.Env = append(devspaceCmd.Env, fmt.Sprintf("KUBECONFIG=%s", filesystem.KubeConfigFilePath()))
		err = devspaceCmd.Run()
		if err != nil {
			return err
		}

		return nil

	},
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {

		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		return cobracompletion.GetVecuCompletionList(toComplete)
	},
}

func init() {
	devspaceCmd.AddCommand(devspacedevCmd)

	devspacedevCmd.Flags().StringVarP(&pipeline, "pipeline", "p", "dev", "Pipeline to run (dev, ci, etc)")
}
