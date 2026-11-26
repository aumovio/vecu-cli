/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var createNoWait = false

// createCmd represents the create command
var createCmd = &cobra.Command{
	Use:   "create <vecuName> --config <vecuConfigName> --version <vecuConfigVersion> --partitions <part1,part2>",
	Short: "Create a vECU",
	Long: `Creates a new vECU in the connected project with the given name based on the given vECU configuration.
Autocompletion is available for the --config, --version and --partitions/-p flags.
The version is only autocompleted if the --config flag is provided first.
Either --config or --from-file flags are required.
If --version flag is not set, the latest version of a vECU configuration is used.
If --partitions/-p flag is not set, all partitions for a vECU configuration are used.`,
	Example: `vecu create <user>-vecu     --config ad_cockpit_hpc --version 1.x.x		// create ad_cockpit_hpc vecu with android, linux, aar, qnx and car using version 1.x.x
vecu create <user>-vecu     --config ad_cockpit_hpc -p licoos -p acoos		// create ad_cockpit_hpc vecu with selected partitions linux and android using using the latest version
vecu create <user>-aux	    --config dev_linux_ad_cockpit_hpc			// create a dev environment for linux development/debugging
vecu create <user>-vecu	    --from-file .\config.yaml				// create a custom vecu using the configuration defined in .\config.yaml`,
	RunE: func(cmd *cobra.Command, args []string) error {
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

		ctx := context.Background()

		var vecuConfiguration api.CreateVECUObject_Configuration
		if vecuConfigName != "" {
			vecuConfigRequestObject := api.VECUConfigurationRequestObject{
				ConfigName: vecuConfigName,
				Version: func() *string {
					if vecuConfigVersion != "" {
						return &vecuConfigVersion
					}
					return nil
				}(),
				PartitionsToStart: func() *[]api.PartitionName {
					if len(vecuPartitions) > 0 {
						return convertToPartitionNames(vecuPartitions)
					}
					return nil
				}(),
			}
			fmt.Printf("CREATE vECU request\nNAME:         %s", vecuName)
			fmt.Println(vecuConfigRequestObject)

			// Convert the released configuration into the internal CreateVECUObject_Configuration format used by the backend.
			// This sets the ConfigType to "released" and serializes the configuration into the union field.
			err = vecuConfiguration.FromVECUConfigurationRequestObject(vecuConfigRequestObject)
			if err != nil {
				return fmt.Errorf("failed to set configuration: %w", err)
			}
		} else {
			msg := fmt.Sprintf(`CREATE vECU request
NAME:         %s
CONFIG:       %s`,
				vecuName,
				vecuConfigPath)
			fmt.Println(msg)

			customConfig, err := loadCustomConfigFromFile(vecuConfigPath)
			if err != nil {
				return fmt.Errorf("failed to load custom configuration: %w", err)
			}

			// Convert the custom configuration into the internal CreateVECUObject_Configuration format used by the backend.
			// This sets the ConfigType to "custom" and serializes the configuration into the union field.
			err = vecuConfiguration.FromVECUCustomConfiguration(*customConfig)
			if err != nil {
				return fmt.Errorf("failed to set configuration: %w", err)
			}
		}

		vecu := api.CreateVECUObject{
			DisplayName:   vecuName,
			Configuration: vecuConfiguration,
		}

		_, err = c.CreateVecu(ctx, vecu)

		if err != nil {
			return err
		}

		fmt.Println("✅ CREATE requested")

		if createNoWait {
			return nil
		}

		s := spinner.New(
			spinner.CharSets[11],
			100*time.Millisecond,
			spinner.WithColor("green"),
			spinner.WithFinalMSG("✅ CREATE successful\n"),
		)
		s.Start()
		defer s.Stop()

		err = c.PollForVecuState(ctx, vecuName, "ACTIVE", func(msg string) {
			s.Suffix = fmt.Sprintf("  %s", msg)
		})

		if err != nil {
			s.FinalMSG = "❌ CREATE failed\n"
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(createCmd)

	createCmd.Flags().BoolVar(&createNoWait, "no-wait", false, "Do not wait for vecu creation to be complete")
	createCmd.Flags().StringVar(&vecuConfigName, "config", "", "Name of the vecu configuration to use")
	createCmd.Flags().StringVar(&vecuConfigVersion, "version", "", "Version of the vecu configuration to use (default: latest version)")
	createCmd.Flags().StringSliceVarP(&vecuPartitions, "partitions", "p", nil, "Partition/partitions to start")
	createCmd.Flags().StringVar(&vecuConfigPath, "from-file", "", "Path to a YAML file containing the vecu configuration")

	err := createCmd.RegisterFlagCompletionFunc("config", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return cobracompletion.GetVecuConfigurationNamesCompletionList(toComplete)
	})
	cobra.CheckErr(err)

	err = createCmd.RegisterFlagCompletionFunc("version", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return cobracompletion.GetVecuConfigurationVersionsCompletionList(vecuConfigName, toComplete)
	})
	cobra.CheckErr(err)

	err = createCmd.RegisterFlagCompletionFunc("partitions", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return cobracompletion.GetPartitionsForVecuConfigCompletionList(vecuConfigName, vecuConfigVersion, toComplete)
	})
	cobra.CheckErr(err)

	createCmd.MarkFlagsOneRequired("config", "from-file")
	createCmd.MarkFlagsMutuallyExclusive("config", "from-file")
	createCmd.MarkFlagsMutuallyExclusive("from-file", "version")
	createCmd.MarkFlagsMutuallyExclusive("from-file", "partitions")
}

func convertToPartitionNames(vecuPartitions []string) *[]api.PartitionName {
	var partitions []api.PartitionName
	for _, p := range vecuPartitions {
		partitions = append(partitions, api.PartitionName(strings.TrimSpace(p)))
	}
	return &partitions
}

func loadCustomConfigFromFile(vecuConfigPath string) (*api.VECUCustomConfiguration, error) {
	// Read the YAML file provided as a path via --from-file flag.
	data, err := os.ReadFile(vecuConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Unmarshal YAML into a generic map to strip away YAML-specific features and normalize the structure.
	var rawMap map[string]any
	err = yaml.Unmarshal(data, &rawMap)
	if err != nil {
		return nil, fmt.Errorf("failed to parse YAML config: %w", err)
	}

	// Convert the generic map to JSON because the VECUCustomConfiguration struct is designed to be deserialized from JSON.
	jsonData, err := json.Marshal(rawMap)
	if err != nil {
		return nil, fmt.Errorf("failed to convert YAML to JSON: %w", err)
	}

	// Unmarshal JSON into the strongly typed VECUCustomConfiguration struct.
	var customConfig api.VECUCustomConfiguration
	err = json.Unmarshal(jsonData, &customConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal into VECUCustomConfiguration: %w", err)
	}

	return &customConfig, nil
}
