/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

//go:embed devspace_template_devcontainer.yaml
var templateDataDevcontainer string

type YamlDataDevcontainer struct {
	ContainingFolderName string
	DevcontainerConfig   string
	DevcontainerVersion  string
	IsAndroid            bool
}

var initDevcontainerCmd = &cobra.Command{
	Use:   "devcontainer <devcontainer-config> / [--vecu <vecuName>]",
	Short: "Initialize devspace config for devcontainer",
	Long: `Initializes a devspace configuration based on the devcontainer given.

Arguments:
  <devcontainer-config>: Name of the aux vECU configuration,
  --vecu <vecuName>: Name of the aux vECU for which the devspace configuration file should be generated, based on the partition type (Android or non-Android).`,

	Example: `Default linux container:
  vecu devspace init devcontainer dev_linux_ad_cockpit_hpc

Default androidstudio container:
  vecu devspace init devcontainer dev_android_ad_cockpit_hpc

Initialize devspace configuration for a specific aux vECU:
  vecu devspace init devcontainer --vecu <uid>-aux-vecu`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVecuConfigurationNamesCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		const fileName string = "devspace.yaml"

		_, err := os.Stat(fileName)
		if err == nil {
			return fmt.Errorf("%s file already exists", fileName)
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

		var yamlData YamlDataDevcontainer

		if len(args) == 1 {
			if cmd.Flags().Changed("vecu") {
				return fmt.Errorf("the --vecu flag is not supported when a positional argument (representing vecuConfig) is provided")
			}

			yamlData.DevcontainerConfig = args[0]

		} else if len(args) == 0 && cmd.Flags().Changed("vecu") {
			yamlData.DevcontainerConfig, err = c.GetVecuConfig(ctx, vecu)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("either provide a single positional argument representing vecuConfig, or use the --vecu flag to specify a aux vECU name — but not both")
		}

		yamlData.DevcontainerVersion, err = c.GetLatestVersionForVecuConfig(ctx, yamlData.DevcontainerConfig)
		if err != nil {
			return err
		}

		configData, err := c.GetVecuConfigurationFileByConfigName(ctx, yamlData.DevcontainerConfig, yamlData.DevcontainerVersion)
		if err != nil {
			return err
		}

		yamlData.IsAndroid, err = isAndroidStudioPartitionPresentInVecuConfigData(configData)
		if err != nil {
			return err
		}

		currentWorkingDir, err := os.Getwd()
		if err != nil {
			return err
		}

		// vecu name is restricted to 25 chars
		yamlData.ContainingFolderName = filepath.Base(currentWorkingDir)
		if len(yamlData.ContainingFolderName) > 10 {
			yamlData.ContainingFolderName = yamlData.ContainingFolderName[:10]
		}

		tmpl, err := template.New("devspace.yaml").Parse(templateDataDevcontainer)
		if err != nil {
			return err
		}

		file, err := os.Create(fileName)
		if err != nil {
			return fmt.Errorf("error creating file %s", err)
		}
		defer file.Close()

		err = tmpl.Execute(file, yamlData)
		if err != nil {
			return fmt.Errorf("error executing template %s", err)
		}

		fmt.Println("devspace.yaml file created")
		return nil
	},
}

func init() {
	initCmd.AddCommand(initDevcontainerCmd)

	initDevcontainerCmd.Flags().StringVar(&vecu, "vecu", "", "name of the aux vECU for which the devspace.yaml file should be generated")

	_ = initDevcontainerCmd.RegisterFlagCompletionFunc("vecu", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return cobracompletion.GetVecuCompletionList(toComplete)
	})
}

func isAndroidStudioPartitionPresentInVecuConfigData(configData []byte) (bool, error) {
	var parsed struct {
		Partitions []struct {
			PartitionName string `yaml:"partitionName"`
			PartitionType string `yaml:"partitionType"`
		} `yaml:"partitions"`
	}

	if err := yaml.Unmarshal(configData, &parsed); err != nil {
		return false, err
	}

	for _, p := range parsed.Partitions {
		if p.PartitionName == "androidstudio" {
			return true, nil
		}
	}

	return false, nil
}
