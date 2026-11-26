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

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v2"
)

//go:embed devspace_template_direct_device_connection.yaml
var templateDataDirectDeviceConnection string

type Partition struct {
	Name string
	Type string
}

type YamlDataDevice struct {
	ContainingFolderName string
	VecuConfig           string
	VecuName             string
	Partitions           []Partition
}

var initDeviceCmd = &cobra.Command{
	Use:   "device <deviceConfig> / [--vecu <vecuName>]",
	Short: "Initialize devspace config for direct device connection",
	Long: `Initializes a devspace configuration based on a predefined device configuration or a specific vECU name for direct device connection.

Arguments:
  <deviceConfig>: Name of the vECU configuration,
  --vecu <vecuName>: Name of the vECU for which the devspace configuration file should be generated based on its partition types`,

	Example: `Default predefined device configuration:
  vecu devspace init device generic_perf_platform

Initialize devspace configuration by dynamically detecting partitions of a specified vECU:
  vecu devspace init device --vecu <uid>-vecu`,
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

		var yamlData YamlDataDevice

		if len(args) == 1 {
			if cmd.Flags().Changed("vecu") {
				return fmt.Errorf("the --vecu flag is not supported when a positional argument (representing vecuConfig) is provided")
			}

			yamlData.VecuConfig = args[0]

			vecuConfigVersion, err := c.GetLatestVersionForVecuConfig(context.Background(), yamlData.VecuConfig)
			if err != nil {
				return err
			}

			configData, err := c.GetVecuConfigurationFileByConfigName(context.Background(), yamlData.VecuConfig, vecuConfigVersion)
			if err != nil {
				return err
			}

			yamlData.Partitions, err = getPartitionsFromVecuConfig(configData)
			if err != nil {
				return err
			}

		} else if len(args) == 0 && cmd.Flags().Changed("vecu") {
			yamlData.VecuName = vecu

			vecuPartitions, err := c.GetVecuPartitions(context.Background(), yamlData.VecuName)
			if err != nil {
				return err
			}

			yamlData.Partitions = convertDevicePartitions(vecuPartitions)

		} else {
			return fmt.Errorf("either provide a single positional argument representing vecuConfig, or use the --vecu flag to specify a vECU name — but not both")
		}

		if err != nil {
			return fmt.Errorf("failed to get partitions: %w", err)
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

		tmpl, err := template.New("devspace.yaml").Parse(templateDataDirectDeviceConnection)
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
	initCmd.AddCommand(initDeviceCmd)

	initDeviceCmd.Flags().StringVar(&vecu, "vecu", "", "name of the vECU for which the devspace.yaml file should be generated based on its partition types")

	_ = initDeviceCmd.RegisterFlagCompletionFunc("vecu", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return cobracompletion.GetVecuCompletionList(toComplete)
	})
}

func getPartitionsFromVecuConfig(configData []byte) ([]Partition, error) {
	var parsed struct {
		Partitions []struct {
			PartitionName string `yaml:"partitionName"`
			PartitionType string `yaml:"partitionType"`
		} `yaml:"partitions"`
	}

	if err := yaml.Unmarshal(configData, &parsed); err != nil {
		return nil, err
	}

	var partitions []Partition
	hasBastion := false

	for _, p := range parsed.Partitions {
		partitions = append(partitions, Partition{
			Name: p.PartitionName,
			Type: p.PartitionType,
		})
		if p.PartitionType == "bastion" {
			hasBastion = true
		}
	}

	if !hasBastion {
		partitions = append(partitions, Partition{
			Name: "bastion",
			Type: "bastion",
		})
	}

	return partitions, nil
}

func convertDevicePartitions(vecuPartitions []api.DevicePartition) []Partition {
	var partitions []Partition
	for _, p := range vecuPartitions {
		partitions = append(partitions, Partition{
			Name: p.PartitionName,
			Type: p.PartitionType,
		})
	}
	return partitions
}
