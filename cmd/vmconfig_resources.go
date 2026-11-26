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
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var vmConfigResourcesOutputFormat string
var vmConfigResourcesMarshalIndent = json.MarshalIndent

var vmconfigResourcesCmd = &cobra.Command{
	Use:     "resources",
	Short:   "Get available AWS resources for VM configurations",
	Long:    `Retrieves available AWS resources (AMIs, instance types, EBS volume types) for VM configuration.`,
	Example: `vecu vmconfig resources						// list available AWS resources for VM configurations in table format`,

	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 0 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected no arguments, got %d", len(args))
		}

		serverURL, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverURL)
		if err != nil {
			return err
		}

		resources, err := c.GetVmConfigurationResources(context.Background())
		if err != nil {
			return err
		}

		return printVmConfigResources(resources, vmConfigResourcesOutputFormat)
	},
}

func init() {
	vmConfigCmd.AddCommand(vmconfigResourcesCmd)
	vmconfigResourcesCmd.Flags().StringVarP(&vmConfigResourcesOutputFormat, "output", "o", "table", "Output format (table, json)")

	err := vmconfigResourcesCmd.RegisterFlagCompletionFunc("output", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"table", "json"}, cobra.ShellCompDirectiveNoFileComp
	})
	cobra.CheckErr(err)
}

func printVmConfigResources(resources *api.ListVMConfigResourcesResponse, outputFormat string) error {
	switch outputFormat {
	case "json":
		out, err := vmConfigResourcesMarshalIndent(resources, "", "  ")
		if err != nil {
			return err
		}
		_, _ = os.Stdout.Write(out)
		_, _ = os.Stdout.Write([]byte("\n"))
		return nil
	case "table":
		fmt.Println("IMAGES")
		fmt.Printf("%-24s %-28s %s\n", "ID", "NAME", "DESCRIPTION")
		for _, image := range resources.Images {
			fmt.Printf("%-24s %-28s %s\n", safeString(image.Id), safeString(image.Name), safeString(image.Description))
		}
		fmt.Println()

		fmt.Println("INSTANCE_TYPES")
		fmt.Printf("%-20s %s\n", "ID", "DESCRIPTION")
		for _, instanceType := range resources.InstanceTypes {
			fmt.Printf("%-20s %s\n", safeString(instanceType.Id), safeString(instanceType.Description))
		}
		fmt.Println()

		fmt.Println("EBS_VOLUME_TYPES")
		fmt.Printf("%-20s %s\n", "ID", "DESCRIPTION")
		for _, volumeType := range resources.EbsVolumeTypes {
			fmt.Printf("%-20s %s\n", safeString(volumeType.Id), safeString(volumeType.Description))
		}
		return nil
	default:
		return fmt.Errorf("unsupported output format: %s", outputFormat)
	}
}
