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

// varVmListCmd represents the vm list command
var varVmListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available EC2 Windows VMs",
	Long:  `Lists all available EC2 Windows virtual machines that were created in the project.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}

		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		vmList, err := c.GetListVms(context.Background(), true)
		if err != nil {
			return err
		}

		slog.Debug("VmList", "client", c)
		return printVmList(*vmList)
	},
}

func init() {
	vmCmd.AddCommand(varVmListCmd)
}

func printVmList(vmList api.ListvmResponse) error {
	const vm_format = "%-30s %-15s %-15s %-15s %-25s %-25s\n"
	fmt.Printf(vm_format, "NAME", "IP_ADDRESS", "USERNAME", "STATUS", "STARTED_AT", "STOP_SCHEDULED_AT")
	for _, vm := range vmList {
		ipAddressStr := convertIpOrShowDefault(vm.IpAddress)
		startedAtStr := convertStartedAtTimeOrShowDefault(vm.StartedAt)
		estimatedStopStr := convertVmEstimatedStopTimeOrShowDefault(vm.EstimatedStop)
		fmt.Printf(vm_format, vm.Name, ipAddressStr, vm.Username, vm.Status, startedAtStr, estimatedStopStr)
	}
	return nil
}

func convertIpOrShowDefault(ipField *string) string {
	if ipField == nil {
		return ""
	}
	return *ipField
}

func convertStartedAtTimeOrShowDefault(startedAtField api.VmStatusResponse_StartedAt) string {
	startedAt, err := startedAtField.AsVmStatusResponseStartedAt0()
	if err != nil {
		return ""
	}
	if startedAt.IsZero() {
		return ""
	}
	return startedAt.In(time.Local).Format(format.TimestampFormat)
}

func convertVmEstimatedStopTimeOrShowDefault(estimatedStopField *api.VmStatusResponse_EstimatedStop) string {
	if estimatedStopField == nil {
		return ""
	}
	estimatedStop, err := estimatedStopField.AsVmStatusResponseEstimatedStop0()
	if err != nil {
		return ""
	}
	if estimatedStop.IsZero() {
		return ""
	}
	return estimatedStop.In(time.Local).Format(format.TimestampFormat)
}
