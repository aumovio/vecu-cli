/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var outputFormat string
var showAllVersions bool

// vecuconfigListCmd represents the vecuconfig list command
var vecuconfigListCmd = &cobra.Command{
	Use:   "list (<vecuConfigName>)",
	Short: "List vECU configurations",
	Long: `Lists vECU configurations in table or JSON format.

By default only latest version of each vECU configuration is listed.
To show all versions, use the --all/-a flag.
To output in JSON format, use the --output/-o flag and set it to 'json'. The default value is 'table'.
The command allows filtering by vECU configuration name by passing it as an argument.
Autocompletion is available for the vECU configuration names.`,
	Example: `vecu vecuconfig list						// list latest version of all vECU configurations in table format
vecu vecuconfig list ad_cockpit_hpc --output json --all		// list all versions of the 'ad_cockpit_hpc' vECU configuration in JSON format`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cobracompletion.GetVecuConfigurationNamesCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) > 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected maximum one argument, got %d", len(args))
		}

		var vecuConfigName string
		if len(args) == 1 {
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

		vecuConfigList, err := c.GetVecuConfigurationList(context.Background())
		if err != nil {
			return err
		}

		filteredConfigList := &api.ListVECUConfigResponse{}

		for _, config := range *vecuConfigList {
			if vecuConfigName != "" && *config.ConfigName != vecuConfigName {
				continue
			}
			if showAllVersions {
				*filteredConfigList = append(*filteredConfigList, config)
			} else {
				latestOnlyList, err := GetLatestVecuConfigAsList(*vecuConfigList, config.ConfigName)
				if err != nil {
					return err
				}
				*filteredConfigList = append(*filteredConfigList, (*latestOnlyList)...)
			}
		}

		// Fetch quota info; if unavailable (e.g. insufficient permissions), proceed without it
		quotaResponse, _ := c.GetQuota(context.Background())

		return printVecuConfigurationList(*filteredConfigList, outputFormat, quotaResponse)
	},
}

func init() {
	vecuconfigCmd.AddCommand(vecuconfigListCmd)
	vecuconfigListCmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "Output format (table, json)")
	vecuconfigListCmd.Flags().BoolVarP(&showAllVersions, "all", "a", false, "Show all versions of each vECU configuration, not just the latest one")

	err := vecuconfigListCmd.RegisterFlagCompletionFunc("output", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"table", "json"}, cobra.ShellCompDirectiveNoFileComp
	})
	cobra.CheckErr(err)
}

func printVecuConfigurationList(vecuConfigList api.ListVECUConfigResponse, outputFormat string, quotaResponse *api.ListGetQuotasResponse) error {
	switch outputFormat {
	case "table":
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "NAME\tVERSION\tRELEASE_DATE\tTYPE\tPARTITIONS\tQUOTA\tREMAINING_ALLOWANCE")

		quotaMap := buildQuotaMap(quotaResponse)

		for _, config := range vecuConfigList {
			quota, remaining := lookupQuota(quotaMap, *config.ConfigName)
			for _, version := range *config.Versions {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", *config.ConfigName, version.Version, version.ReleaseDate.Format(time.DateOnly), *version.InstanceType, formatPartitions(version.Partitions), quota, remaining)
			}
		}
		w.Flush()
	case "json":
		configListJSON, err := json.MarshalIndent(vecuConfigList, "", "  ")
		if err != nil {
			return err
		}
		os.Stdout.Write(configListJSON[:])
	default:
		return fmt.Errorf("unsupported output format: %s", outputFormat)
	}
	return nil
}

func formatPartitions(partitions *[]api.PartitionName) string {
	if partitions != nil {
		return strings.Join(*partitions, ", ")
	}
	return "none"
}

type quotaInfo struct {
	quota     int
	remaining int
}

func buildQuotaMap(quotaResponse *api.ListGetQuotasResponse) map[api.ConfigName]quotaInfo {
	m := make(map[api.ConfigName]quotaInfo)
	if quotaResponse == nil {
		return m
	}
	for _, q := range quotaResponse.QuotasForEachVecuConfig {
		m[q.ConfigName] = quotaInfo{quota: int(q.Quota), remaining: q.RemainingAllowance}
	}
	return m
}

func lookupQuota(quotaMap map[api.ConfigName]quotaInfo, configName api.ConfigName) (string, string) {
	if info, ok := quotaMap[configName]; ok {
		return fmt.Sprintf("%d", info.quota), fmt.Sprintf("%d", info.remaining)
	}
	return "N/A", "N/A"
}

func GetLatestVecuConfigAsList(configList api.ListVECUConfigResponse, configName *api.ConfigName) (*api.ListVECUConfigResponse, error) {
	for _, config := range configList {
		if *config.ConfigName == *configName {
			if config.Versions == nil || len(*config.Versions) == 0 {
				return nil, fmt.Errorf("no versions found for config %q", *configName)
			}

			versions := *config.Versions
			slices.SortFunc(versions, func(a, b api.ConfigurationVersion) int {
				return apiclient.CompareVersions(a.Version, b.Version)
			})

			latestVersion := versions[len(versions)-1]

			return &api.ListVECUConfigResponse{
				{
					ConfigName: config.ConfigName,
					Versions:   &[]api.ConfigurationVersion{latestVersion},
				},
			}, nil
		}
	}
	return nil, fmt.Errorf("configuration with name %q not found", *configName)
}
