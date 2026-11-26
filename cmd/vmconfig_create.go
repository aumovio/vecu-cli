/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
	"sigs.k8s.io/yaml"
)

var createVmConfigRequestFile string
var createVmConfigRequestVersion string

var vmConfigCreateCmd = &cobra.Command{
	Use:   "create <configName>",
	Short: "Create a new VM configuration",
	Long: `Creates a new VM configuration from a YAML or JSON request body.
The configuration payload is read from --file, which can also be '-' to read from stdin.
The --version flag is required because VM configuration versions are user-defined.`,
	Example: `vecu vm vmconfig create <configName> --version v1.0.0 --file vmconfig.yaml
cat vmconfig.yaml | vecu vmconfig create <configName> --version v1.0.0 --file -`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly one argument, got %d", len(args))
		}

		request, err := loadVmConfigCreateRequest(createVmConfigRequestFile)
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

		res, err := client.CreateVmConfiguration(
			context.Background(),
			args[0],
			createVmConfigRequestVersion,
			*request,
		)
		if err != nil {
			return err
		}

		fmt.Println("✅ CREATE VM configuration successful")
		fmt.Println(res)

		return nil
	},
}

func loadVmConfigCreateRequest(source string) (*api.VMConfigCreateRequest, error) {
	data, err := readVmConfigCreateRequestSource(source)
	if err != nil {
		return nil, err
	}

	var request api.VMConfigCreateRequest
	if err := yaml.Unmarshal(data, &request); err != nil {
		return nil, fmt.Errorf("failed to parse VM config request: %w", err)
	}

	return &request, nil
}

func readVmConfigCreateRequestSource(source string) ([]byte, error) {
	if source == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, fmt.Errorf("failed to read VM config request from stdin: %w", err)
		}
		return data, nil
	}

	data, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf("failed to read VM config request file: %w", err)
	}

	return data, nil
}

func init() {
	vmConfigCmd.AddCommand(vmConfigCreateCmd)
	vmConfigCreateCmd.Flags().StringVar(&createVmConfigRequestVersion, "version", "", "User-defined VM configuration version (required)")
	vmConfigCreateCmd.Flags().StringVar(&createVmConfigRequestFile, "file", "", "YAML or JSON file with the VM configuration request body, or '-' for stdin (required)")
	_ = vmConfigCreateCmd.MarkFlagRequired("version")
	_ = vmConfigCreateCmd.MarkFlagRequired("file")
}
