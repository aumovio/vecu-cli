/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/aumovio/vecu-cli/internal/format"
	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all vECUs",
	Long:  `Lists all available vECUs that have been created in the current project.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}
		vecuList, err := c.GetListVecus(context.Background(), true)
		if err != nil {
			return err
		}
		slog.Debug("VecuList", "client", c)
		return printVecuList(*vecuList)
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func printVecuList(vecuList api.ListVECUResponse) error {
	const vecu_format = "%-25s %-15s %-30s %-10s %-25s %-25s \n"
	fmt.Printf(vecu_format, "NAME", "STATE", "CONFIG", "VERSION", "CREATED_AT", "STOP_SCHEDULED_AT")
	for _, vecu := range vecuList {
		state, err := vecu.State.Discriminator()
		if err != nil {
			slog.Warn("Failed to get state", "ERROR", err)
			continue
		}
		configName := safeStr(vecu.Configuration.ConfigName)
		configVersion := safeStr(vecu.Configuration.Version)
		createdAtStr := vecu.CreatedAt.In(time.Local).Format(format.TimestampFormat)
		estimatedStopStr := convertVecuEstimatedStopTimeOrShowDefault(vecu.EstimatedStop)
		fmt.Printf(vecu_format, vecu.DisplayName, state, configName, configVersion, createdAtStr, estimatedStopStr)
	}
	return nil
}

func safeStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func convertVecuEstimatedStopTimeOrShowDefault(estimatedStopField *api.VECUStatusResponse_EstimatedStop) string {
	if estimatedStopField == nil {
		return ""
	}
	estimatedStop, err := estimatedStopField.AsVECUStatusResponseEstimatedStop0()
	if err != nil {
		return ""
	}
	if estimatedStop.IsZero() {
		return ""
	}
	return estimatedStop.In(time.Local).Format(format.TimestampFormat)
}
