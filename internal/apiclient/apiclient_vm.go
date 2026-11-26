/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
)

// GetListVms retrieves all available VM instances.
// If sorted is true, the list will be sorted by name.
// It returns a pointer to ListvmResponse containing VM statuses, or an error if the request fails or the response is invalid.
func (c *ApiClient) GetListVms(ctx context.Context, sorted bool) (*api.ListvmResponse, error) {
	resp, err := c.Api.GetV1VmWithResponse(ctx)
	if err != nil {
		return nil, err
	}

	return resp.Result(sorted)
}

// GetListVmDisplayNames retrieves the display names of all VMs.
// It returns a slice of VMDisplayName or an error if the VM list cannot be retrieved.
func (c *ApiClient) GetListVmDisplayNames(ctx context.Context) ([]api.VMDisplayName, error) {
	vmList, err := c.GetListVms(ctx, false)
	if err != nil {
		return nil, err
	}

	var vmDisplayNames []string

	for _, vm := range *vmList {
		vmDisplayNames = append(vmDisplayNames, vm.Name)
	}

	return vmDisplayNames, nil
}

// GetVmId finds the ID of a virtual machine by its display name.
// It returns a pointer to VmId or an error if the VM is not found or the request.
func (c *ApiClient) GetVmId(ctx context.Context, vmName api.VMDisplayName) (*api.VmId, error) {
	vmList, err := c.GetListVms(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("failed to list VMs: %w", err)
	}

	for _, vm := range *vmList {
		if vm.Name == vmName {
			return &vm.VmId, nil
		}
	}

	return nil, fmt.Errorf("VM with name '%s' not found", vmName)
}

// GetVmEstimatedStop retrieves the EstimatedStop of a VM by its display name.
// It returns the VM EstimatedStop as a pointer or an error if the VM/status is not found.
func (c *ApiClient) GetVmEstimatedStop(ctx context.Context, vmName api.VMDisplayName) (*api.VmStatusResponse_EstimatedStop, error) {
	vmList, err := c.GetListVms(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("failed to list VMs: %w", err)
	}

	for _, vm := range *vmList {
		if vm.Name == vmName {
			return vm.EstimatedStop, nil
		}
	}

	return nil, fmt.Errorf("VM with name '%s' not found", vmName)
}

// GetVmInfo retrieves detailed information about a single VM instance by its display name.
// It returns a pointer to VmStatusResponse containing the VM's metadata and status or an error if the request fails or the response is invalid.
func (c *ApiClient) GetVmInfo(ctx context.Context, vmName api.VMDisplayName) (*api.VmStatusResponse, error) {
	vmId, err := c.GetVmId(ctx, vmName)
	if err != nil {
		return nil, err
	}

	resp, err := c.Api.GetV1VmVmIdWithResponse(ctx, *vmId)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// StartVm starts a VM identified by its display name.
// It returns a slice of VmCommandResponse structs or an error if the request fails.
func (c *ApiClient) StartVm(ctx context.Context, vmName api.VMDisplayName) ([]api.VmCommandResponse, error) {
	return c.triggerCommandEmptyBodyVm(ctx, vmName, api.VmCmdParameterStart, nil, nil)
}

// StopVm stops a VM by identified its display name.
// It returns a slice of VmCommandResponse structs or an error if the request fails.
func (c *ApiClient) StopVm(ctx context.Context, vmName api.VMDisplayName) ([]api.VmCommandResponse, error) {
	return c.triggerCommandEmptyBodyVm(ctx, vmName, api.VmCmdParameterStop, nil, nil)
}

// RefreshVm refreshes a VM by identified its display name.
// It returns a slice of VmCommandResponse structs or an error if the request fails.
func (c *ApiClient) RefreshVm(ctx context.Context, vmName api.VMDisplayName) ([]api.VmCommandResponse, error) {
	return c.triggerCommandEmptyBodyVm(ctx, vmName, api.VmCmdParameterRefresh, nil, nil)
}

// ScheduleVm schedules a task (start/stop/cancel) for a VM identified by its display name.
// For start/stop, scheduleTime must be provided; for cancel it may be nil.
// It returns a slice of VmCommandResponse structs or an error if the request fails.
func (c *ApiClient) ScheduleVm(ctx context.Context, vmName api.VMDisplayName, task api.VmTaskParameter, scheduleTime *api.VmTimeParameter) ([]api.VmCommandResponse, error) {
	return c.triggerCommandEmptyBodyVm(ctx, vmName, api.VmCmdParameterSchedule, &task, scheduleTime)
}

// ProtectVm manages VM stop protection for a VM identified by its display name.
// task must be enable or disable.
// protectTime is optional.
// It returns a slice of VmCommandResponse structs or an error if the request fails.
func (c *ApiClient) ProtectVm(ctx context.Context, vmName api.VMDisplayName, task api.VmTaskParameter, protectTime *api.VmTimeParameter) ([]api.VmCommandResponse, error) {
	return c.triggerCommandEmptyBodyVm(ctx, vmName, api.VmCmdParameterProtect, &task, protectTime)
}

// triggerCommandEmptyBodyVm sends a command (start/stop/refresh/schedule/protect) to a VM instance.
// It returns a slice of VmCommandResponse structs or an error if the request fails or the response is invalid.
func (c *ApiClient) triggerCommandEmptyBodyVm(ctx context.Context, vmName api.VMDisplayName, cmd api.VmCmdParameter, task *api.VmTaskParameter, scheduleTime *api.VmTimeParameter) ([]api.VmCommandResponse, error) {
	vmId, err := c.GetVmId(ctx, vmName)
	if err != nil {
		return nil, err
	}

	resp, err := c.Api.PutV1VmVmIdWithResponse(
		ctx,
		*vmId,
		&api.PutV1VmVmIdParams{
			Cmd:  cmd,
			Task: task,
			Time: scheduleTime,
		},
	)
	if err != nil {
		return nil, err
	}

	res, err := resp.Result()
	if err != nil {
		return nil, err
	}

	switch castRes := res.(type) {
	case *api.VmCommandResponse:
		return []api.VmCommandResponse{*castRes}, nil
	case *api.VmListCommandResponse:
		if len(*castRes) == 0 {
			return nil, fmt.Errorf("empty response list")
		}
		return *castRes, nil
	default:
		return nil, fmt.Errorf("unexpected response type: %T", castRes)
	}
}

// CreateVm creates a new VM instance with the given configuration.
// It returns a pointer to CreateVMObjectResponse or an error if the request fails.
func (c *ApiClient) CreateVm(ctx context.Context, vm api.PostV1VmJSONRequestBody) (*api.CreateVMObjectResponse, error) {
	resp, err := c.Api.PostV1VmWithResponse(ctx, vm)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// PollForVmState continuously checks the status of a virtual machine until it matches one of the expected states.
// Calls updateMsg with the current status on each poll.
// It returns an error if the VM info cannot be retrieved for a reason other than the VM not yet being listed.
func (c *ApiClient) PollForVmState(ctx context.Context, vmName api.VMDisplayName, expectedStates []api.VMStatus, updateMsg func(string)) error {
	for {
		time.Sleep(1 * time.Second)

		res, err := c.GetVmInfo(ctx, vmName)
		if err != nil {
			// The VM may not be visible in the list yet right after creation; keep polling.
			if err.Error() == fmt.Sprintf("VM with name '%s' not found", vmName) {
				updateMsg("provisioning")
				continue
			}
			return err
		}

		currentStatus := res.Status
		updateMsg(string(currentStatus))

		if slices.Contains(expectedStates, currentStatus) {
			return nil
		}
	}
}

// BulkDeleteVm deletes multiple VMs by their IDs.
// It returns a pointer to DeleteVMListResponse or an error if the request fails.
func (c *ApiClient) BulkDeleteVm(ctx context.Context, vmIds []string, force *bool, deleteEBS *bool, deleteSG *bool) (*api.DeleteVMListResponse, error) {
	resp, err := c.Api.DeleteV1VmWithResponse(
		ctx,
		api.DeleteV1VmJSONRequestBody{
			VmIds:                vmIds,
			Force:                force,
			DeleteEBS:            deleteEBS,
			DeleteSecurityGroups: deleteSG,
		},
	)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// DeleteVmById deletes a single VM identified by its display name.
// It resolves the display name to a VM ID and calls the delete-by-ID endpoint.
// It returns a pointer to VmCommandResponse or an error if the request fails.
func (c *ApiClient) DeleteVmById(ctx context.Context, vmName api.VMDisplayName, force *bool) (*api.VmCommandResponse, error) {
	vmId, err := c.GetVmId(ctx, vmName)
	if err != nil {
		return nil, err
	}

	resp, err := c.Api.DeleteV1VmVmIdWithResponse(
		ctx,
		*vmId,
		&api.DeleteV1VmVmIdParams{
			Force: force,
		},
	)
	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// PollForVmDisappeared polls the VM list until the given VM is no longer found.
// It returns nil when the VM has disappeared, or an error if listing fails.
func (c *ApiClient) PollForVmDisappeared(ctx context.Context, vmName api.VMDisplayName) error {
	for {
		time.Sleep(1 * time.Second)

		vmList, err := c.GetListVms(ctx, false)
		if err != nil {
			return err
		}

		found := false
		for _, vm := range *vmList {
			if vm.Name == vmName {
				found = true
				break
			}
		}

		if !found {
			return nil
		}
	}
}
