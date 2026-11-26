/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/cobracompletion"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"
)

var vmForceDelete = false
var vmDeleteEBS = true
var vmDeleteSG = false
var vmDeleteNoWait = false

func pollForVmDeletion(ctx context.Context, c apiclient.ApiClient, vmName string) error {
	s := spinner.New(
		spinner.CharSets[11],
		100*time.Millisecond,
		spinner.WithColor("red"),
		spinner.WithSuffix(fmt.Sprintf(" DELETE of VM %s in progress...", vmName)),
		spinner.WithFinalMSG(fmt.Sprintf("✅ DELETE successful for VM %v\n", vmName)),
	)
	s.Start()
	defer s.Stop()
	err := c.PollForVmDisappeared(ctx, api.VMDisplayName(vmName))
	if err != nil {
		s.FinalMSG = fmt.Sprintf("❌ failed waiting for DELETE VM %v to complete\n", vmName)
		return err
	}
	return nil
}

// varVmDeleteCmd represents the vm delete command
var varVmDeleteCmd = &cobra.Command{
	Use:   "delete <vmName>...",
	Short: "Delete one or more EC2 VM Instances by name",
	Long:  `Deletes one or more EC2 virtual machine instances identified by their display names.`,
	Example: `
#Delete a single VM by name
vecu vm delete my-vm-1

#Delete multiple VMs by name
vecu vm delete my-vm-1 my-vm-2

#Delete a VM without waiting for completion
vecu vm delete my-vm-1 --no-wait`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return cobracompletion.GetVmCompletionList(toComplete)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected at least one argument <vmName>")
		}

		vmNames := args

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		ctx := context.Background()

		fmt.Printf("DELETE VM(s): %v\n", vmNames)

		forcePtr := &vmForceDelete
		deleteEBSPtr := &vmDeleteEBS
		deleteSGPtr := &vmDeleteSG

		if len(vmNames) > 1 {
			nameByID := map[string]string{}
			var vmIds []string
			for _, vmName := range vmNames {
				vmID, err := c.GetVmId(ctx, api.VMDisplayName(vmName))
				if err != nil {
					return err
				}
				nameByID[*vmID] = vmName
				vmIds = append(vmIds, *vmID)
			}

			respList, err := c.BulkDeleteVm(ctx, vmIds, forcePtr, deleteEBSPtr, deleteSGPtr)
			if err != nil {
				return err
			}

			fmt.Println("✅ DELETE requested")

			errorOccurred := false
			for _, vmId := range respList.Deleted {
				fmt.Printf("✅ DELETE accepted for VM ID: %s\n", vmId)
				if vmDeleteNoWait {
					continue
				}
				if vmName, ok := nameByID[vmId]; ok {
					err = pollForVmDeletion(ctx, *c, vmName)
					if err != nil {
						fmt.Println(err.Error())
						errorOccurred = true
					}
				}
			}

			for _, failed := range respList.Failed {
				id := "<unknown>"
				if failed.VmId != nil {
					id = *failed.VmId
				}
				reason := "unknown reason"
				if failed.Reason != nil {
					reason = *failed.Reason
				}
				fmt.Printf("❌ DELETE failed for VM ID %s: %s\n", id, reason)
				errorOccurred = true
			}

			if errorOccurred {
				return fmt.Errorf("errors occurred during VM deletion")
			}
		} else {
			vmName := api.VMDisplayName(vmNames[0])
			_, err := c.DeleteVmById(ctx, vmName, forcePtr)
			if err != nil {
				return err
			}

			fmt.Println("✅ DELETE requested")

			if vmDeleteNoWait {
				return nil
			}

			err = pollForVmDeletion(ctx, *c, string(vmName))
			if err != nil {
				return err
			}
		}

		return nil
	},
}

func init() {
	vmCmd.AddCommand(varVmDeleteCmd)
	varVmDeleteCmd.Flags().BoolVarP(&vmForceDelete, "force", "f", false, "Force deletion even if VM is in use")
	varVmDeleteCmd.Flags().BoolVar(&vmDeleteEBS, "delete-ebs", true, "Delete attached EBS volumes along with the VM")
	varVmDeleteCmd.Flags().BoolVar(&vmDeleteSG, "delete-sg", false, "Delete associated security group along with the VM")
	varVmDeleteCmd.Flags().BoolVar(&vmDeleteNoWait, "no-wait", false, "Do not wait for VM deletion to complete")
}
