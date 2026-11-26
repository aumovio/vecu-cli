/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"

	"github.com/spf13/cobra"
)

var vmConfigOutputFormat string
var vmConfigShowAllVersions bool
var vmConfigListMarshalIndent = json.MarshalIndent

var vmconfigListCmd = &cobra.Command{
	Use:   "list <vmConfigName>",
	Short: "List VM configurations",
	Long: `Retrieves all stored VM configuration templates with their version history.

By default only latest version of each VM configuration is listed.
To show all versions, use the --all/-a flag.
To output in JSON format, use the --output/-o flag and set it to 'json'.`,
	Example: `vecu vmconfig list						// list latest version of all VM configurations in table format
vecu vmconfig list test_config --output json --all		// list all versions of the 'test_config' VM configuration in JSON format`,

	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVmConfigurationNamesCompletionList(toComplete)
	},
	RunE: runVMConfigList,
}

func init() {
	vmConfigCmd.AddCommand(vmconfigListCmd)
	vmconfigListCmd.Flags().StringVarP(&vmConfigOutputFormat, "output", "o", "table", "Output format (table, json)")
	vmconfigListCmd.Flags().BoolVarP(&vmConfigShowAllVersions, "all", "a", false, "Show all versions of each VM configuration, not just the latest one")

	err := vmconfigListCmd.RegisterFlagCompletionFunc("output", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"table", "json"}, cobra.ShellCompDirectiveNoFileComp
	})
	cobra.CheckErr(err)
}

func runVMConfigList(cmd *cobra.Command, args []string) error {
	if len(args) > 1 {
		if err := cmd.Usage(); err != nil {
			return err
		}
		return fmt.Errorf("expected maximum one argument, got %d", len(args))
	}

	var vmConfigName string
	if len(args) == 1 {
		vmConfigName = args[0]
	}

	serverUrl, err := config.GetCurrentProjectServerUrl()
	if err != nil {
		return err
	}

	c, err := apiclient.New(serverUrl)
	if err != nil {
		return err
	}

	configs, err := c.GetVmConfigurationList(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list VM configs: %w", err)
	}

	filteredList := make(api.ListVMConfigResponse, 0)
	for _, configItem := range *configs {
		if configItem.ConfigName == nil {
			continue
		}
		if vmConfigName != "" && string(*configItem.ConfigName) != vmConfigName {
			continue
		}

		if vmConfigShowAllVersions {
			filteredList = append(filteredList, configItem)
			continue
		}

		latestItem, err := getLatestVmConfigAsList(*configs, configItem.ConfigName)
		if err != nil {
			return err
		}
		filteredList = append(filteredList, (*latestItem)...)
	}

	return printVMConfigList(filteredList, vmConfigOutputFormat)
}

func getLatestVmConfigAsList(configList api.ListVMConfigResponse, configName *api.ConfigName) (*api.ListVMConfigResponse, error) {
	for _, configItem := range configList {
		if configItem.ConfigName == nil || *configItem.ConfigName != *configName {
			continue
		}
		if configItem.Versions == nil || len(*configItem.Versions) == 0 {
			return nil, fmt.Errorf("no versions found for VM configuration %q", *configName)
		}

		versions := *configItem.Versions
		latestVersion := versions[len(versions)-1]
		for _, candidate := range versions[1:] {
			if candidate.Version > latestVersion.Version {
				latestVersion = candidate
			}
		}

		return &api.ListVMConfigResponse{
			{
				ConfigName:   configItem.ConfigName,
				ImageId:      configItem.ImageId,
				InstanceType: configItem.InstanceType,
				Tags:         configItem.Tags,
				Versions:     &[]api.VMConfigVersionInfo{latestVersion},
			},
		}, nil
	}

	return nil, fmt.Errorf("VM configuration with name %q not found", *configName)
}

func printVMConfigList(configs api.ListVMConfigResponse, outputFormat string) error {
	switch outputFormat {
	case "table":
		const vmConfigFormat = "%-30v %-16v %-18v %-24v %-18v\n"
		fmt.Printf(vmConfigFormat, "NAME", "VERSION", "VALIDATION", "INSTANCE_TYPE", "IMAGE_ID")

		for _, config := range configs {
			if config.ConfigName == nil || config.Versions == nil {
				continue
			}
			for _, version := range *config.Versions {
				validation := "pending"
				if version.ValidationStatus != nil {
					if *version.ValidationStatus {
						validation = "valid"
					} else {
						validation = "invalid"
					}
				}

				fmt.Printf(
					vmConfigFormat,
					*config.ConfigName,
					version.Version,
					validation,
					safeString(config.InstanceType),
					safeString(config.ImageId),
				)
			}
		}
	case "json":
		configListJSON, err := vmConfigListMarshalIndent(configs, "", "  ")
		if err != nil {
			return err
		}
		os.Stdout.Write(configListJSON)
		return nil
	default:
		return fmt.Errorf("unsupported output format: %s", outputFormat)
	}

	return nil
}

func safeString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
