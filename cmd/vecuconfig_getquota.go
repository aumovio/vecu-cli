/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// vecuconfigGetQuotaCmd represents the vecuconfig get-quota command
var vecuconfigGetQuotaCmd = &cobra.Command{
	Use:   "get-quota <vecuConfigName>",
	Short: "Get quota for a vECU configuration by name",
	Long: `Gets the quota for the vECU configuration identified by name.

Example: 
Get quota for ad_cockpit_hpc:
  vecu vecuconfig get-quota ad_cockpit_hpc`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVecuConfigurationNamesCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		var vecuConfigName string

		if len(args) == 0 {
			vecuConfigName = ""
		} else if len(args) > 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected maximum one argument, got %d", len(args))
		} else {
			vecuConfigName = args[0]
		}

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		// get quota for all vecu configurations when configName is not passed
		const headerFormat = "%-30s %-10s %-10s\n"
		const quotaFormat = "%-30s %-10d %-10d\n"
		if vecuConfigName == "" {
			resp, err := c.GetQuota(context.Background())
			if err != nil {
				return err
			}
			fmt.Printf("DefaultQuotaForVecuConfigs: %d\n", resp.DefaultQuotaForVecuConfigs)
			fmt.Printf("QuotaForCustomConfigurationVecus: %d\n", resp.QuotaForCustomConfigurationVecus)
			fmt.Println("QuotasForEachVecuConfig:")
			fmt.Printf(headerFormat, "CONFIG_NAME", "QUOTA", "REMAINING_ALLOWANCE")
			for _, quotaInfo := range resp.QuotasForEachVecuConfig {
				fmt.Printf(quotaFormat, quotaInfo.ConfigName, quotaInfo.Quota, quotaInfo.RemainingAllowance)
			}
		} else {
			resp, err := c.GetQuotaVecuConfiguration(context.Background(), api.ConfigName(vecuConfigName))
			if err != nil {
				return err
			}
			fmt.Printf(headerFormat, "CONFIG_NAME", "QUOTA", "REMAINING_ALLOWANCE")
			fmt.Printf(quotaFormat, vecuConfigName, resp.QuotaForThisVecuConfig, resp.RemainingAllowance)
		}

		return nil
	},
}

func init() {
	vecuconfigCmd.AddCommand(vecuconfigGetQuotaCmd)
}
