/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"net/http"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/aumovio/vecu-cli/internal/kubernetes"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configSetProjectNoBrowser bool

func isServerUrlValid(serverUrl string, serviceInfo *api.ServiceInfoResponse, noBrowser bool, nonInteractive bool) error {
	fmt.Println("Checking server URL...")
	client, err := apiclient.NewWithLogin(serverUrl, serviceInfo, noBrowser, nonInteractive)
	if err != nil {
		return err
	}
	resp, err := client.Api.GetHealthcheckWithResponse(context.Background())

	if err != nil {
		return err
	}

	if resp.HTTPResponse.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck of server %v failed with status code %v", serverUrl, resp.HTTPResponse.StatusCode)
	}

	return nil
}

// setProjectCmd represents the setProject command
var configSetProjectCmd = &cobra.Command{
	Use:   "set-project <apiURL>",
	Short: "Set a vECU project",
	Long: `Adds a new vECU project to the configuration file or set an existing project as the current project.
Please find the apiURL (e.g. https://<environment>.<host>/<project>/api) in the Quickstart guide on the UI.`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetProjectServerUrlsCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("you must specify a project id and a tenant id")
		}

		serverUrl := args[0]

		serviceInfo, err := apiclient.FetchServiceInfo(serverUrl, apiclient.DummyBearerToken)
		if err != nil {
			return err
		}

		nonInteractive := viper.GetBool("ci")

		err = isServerUrlValid(serverUrl, serviceInfo, configSetProjectNoBrowser, nonInteractive)
		if err != nil {
			return err
		}

		cfg, err := config.LoadConfig()
		if err == config.ErrNotConfigured {
			cfg, err = config.CreateEmptyConfig()
		}
		if err != nil {
			return err
		}

		newProject := config.NewVecuProject(serverUrl)
		err = cfg.AddProject(newProject)
		if err != nil {
			return err
		}

		err = config.SaveConfig(cfg)
		if err != nil {
			return err
		}

		err = apiclient.UpdateAuthInfoInCache(serverUrl, serviceInfo)
		if err != nil {
			return err
		}

		fmt.Printf("Project %v set as current project.\n", serverUrl)

		err = kubernetes.GenerateKubeConfig()
		if err != nil {
			return err
		}

		err = kubernetes.InvalidateKubernetesToken()
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	viper.AutomaticEnv()
	configCmd.AddCommand(configSetProjectCmd)
	configSetProjectCmd.Flags().BoolVar(&configSetProjectNoBrowser, "no-browser", false, "do not open browser for login")
	configSetProjectCmd.Flags().Bool("non-interactive", false, "run command in non-interactive mode")
	err := viper.BindPFlag("ci", configSetProjectCmd.Flags().Lookup("non-interactive"))
	cobra.CheckErr(err)
	configSetProjectCmd.MarkFlagsMutuallyExclusive("no-browser", "non-interactive")
}
