/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// vecuconfiSetQuotaCmd represents the vecuconfig set-quota command
var vecuconfiSetQuotaCmd = &cobra.Command{
	Use:   "set-quota <vecuConfigName> <quotaValue>",
	Short: "Set quota for a vECU configuration by name",
	Long: `Sets quota for the vECU configuration identified by name.
Quota value rules:
  - Use -1 for unlimited instances.
  - Use 0 to disable the configuration.
  - Use a positive integer (> 0) for a specific limit on concurrent instances.`,
	Example: `Set quota for ad_cockpit_hpc to allow unlimited instances:
  vecu vecuconfig set-quota ad_cockpit_hpc -1
Set quota for ad_cockpit_hpc to disable the configuration:
  vecu vecuconfig set-quota ad_cockpit_hpc 0
Set quota for ad_cockpit_hpc to allow 1 instance:
  vecu vecuconfig set-quota ad_cockpit_hpc 1
`,
	DisableFlagParsing: true,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVecuConfigurationNamesCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 2 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly two arguments, got %d", len(args))
		}

		vecuConfigName := args[0]
		quotaValueStr := args[1]

		quotaValueInt, err := strconv.Atoi(quotaValueStr)
		if err != nil {
			return fmt.Errorf("invalid quota value: %s", quotaValueStr)
		}

		if quotaValueInt < -1 {
			return fmt.Errorf("invalid quota value: %d (must be -1 for unlimited or >= 0)", quotaValueInt)
		}

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		quotaValue := api.QuotaValue(quotaValueInt)
		body := api.PutV1QuotaConfigNameJSONRequestBody{
			QuotaForThisVecuConfig: quotaValue,
		}

		resp, err := c.SetQuotaVecuConfiguration(context.Background(), api.ConfigName(vecuConfigName), body)
		if err != nil {
			return err
		}

		switch quotaValueInt {
		case -1:
			fmt.Printf("Quota for vECU configuration '%s' updated successfully: unlimited instances allowed\n", vecuConfigName)
		case 1:
			fmt.Printf("Quota for vECU configuration '%s' updated successfully: %d instance allowed\n", vecuConfigName, resp.QuotaForThisVecuConfig)
		default:
			fmt.Printf("Quota for vECU configuration '%s' updated successfully: %d instances allowed\n", vecuConfigName, resp.QuotaForThisVecuConfig)
		}

		return nil
	},
}

func init() {
	vecuconfigCmd.AddCommand(vecuconfiSetQuotaCmd)
}
