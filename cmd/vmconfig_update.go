/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

var updateVmConfigRequestFile string
var updateVmConfigRequestVersion string

var vmConfigUpdateCmd = &cobra.Command{
	Use:   "update <configName>",
	Short: "Update an existing VM configuration",
	Long: `Updates an existing VM configuration from a YAML or JSON request body.
The configuration payload is read from --file, which can also be '-' to read from stdin.
The --version flag is required because VM configuration versions are user-defined.`,
	Example: `vecu vmconfig update <configName> --version v1.1.0 --file vmconfig.yaml
cat vmconfig.yaml | vecu vmconfig update <configName> --version v1.1.0 --file -`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
		}

		request, err := loadVmConfigCreateRequest(updateVmConfigRequestFile)
		if err != nil {
			return err
		}

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		client, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		_, err = client.UpdateVmConfiguration(
			context.Background(),
			args[0],
			updateVmConfigRequestVersion,
			*request,
		)
		if err != nil {
			return err
		}

		fmt.Println("✅ UPDATE VM configuration successful")

		return nil
	},
}

func init() {
	vmConfigCmd.AddCommand(vmConfigUpdateCmd)
	vmConfigUpdateCmd.Flags().StringVar(&updateVmConfigRequestVersion, "version", "", "User-defined VM configuration version (required)")
	vmConfigUpdateCmd.Flags().StringVar(&updateVmConfigRequestFile, "file", "", "YAML or JSON file with the VM configuration request body, or '-' for stdin (required)")
	_ = vmConfigUpdateCmd.MarkFlagRequired("version")
	_ = vmConfigUpdateCmd.MarkFlagRequired("file")
}
