/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
)

// GetVecuPartitions retrieves the partitions of a vECU by its name.
// It returns a slice of DevicePartition or an error if the request fails or if the vECU has no partitions.
func (c *ApiClient) GetVecuPartitions(ctx context.Context, vecuName string) ([]api.DevicePartition, error) {
	res, err := c.GetVecu(ctx, vecuName)

	if err != nil {
		return nil, err
	}

	if res.DevicePartitions == nil {
		return nil, fmt.Errorf("vECU %s has no partitions", vecuName)
	}

	return *res.DevicePartitions, nil
}

// GetListPartitionNames retrieves the names of all partitions of a vECU by its name.
// It returns a slice of strings containing the partition names or an error if the request fails.
func (c *ApiClient) GetListPartitionNames(ctx context.Context, vecuName string) ([]string, error) {

	vecuPartitions, err := c.GetVecuPartitions(ctx, vecuName)
	if err != nil {
		return nil, err
	}

	var partitionNames []string
	for _, partition := range vecuPartitions {
		partitionNames = append(partitionNames, partition.PartitionName)
	}
	return partitionNames, nil
}

func (c *ApiClient) StopVecuPartition(ctx context.Context, vecuName string, vecuPartitionName string) ([]api.VecuCommandResponse, error) {
	return c.triggerCommandEmptyBodyVecuPartition(ctx, vecuName, vecuPartitionName, api.CmdParameterStop)
}

func (c *ApiClient) StartVecuPartition(ctx context.Context, vecuName string, vecuPartitionName string) ([]api.VecuCommandResponse, error) {
	return c.triggerCommandEmptyBodyVecuPartition(ctx, vecuName, vecuPartitionName, api.CmdParameterStart)
}

func (c *ApiClient) RestartVecuPartition(ctx context.Context, vecuName string, vecuPartitionName string) ([]api.VecuCommandResponse, error) {
	return c.triggerCommandEmptyBodyVecuPartition(ctx, vecuName, vecuPartitionName, api.CmdParameterRestart)
}

// triggerCommandEmptyBodyVecuPartition sends a command (start/stop) to a Vecu instance.
// It returns a slice of api.VecuCommandResponse structs or an error if the request fails or the response is invalid.
func (c *ApiClient) triggerCommandEmptyBodyVecuPartition(ctx context.Context, vecuName string, vecuPartitionName string, cmd api.CmdParameter) ([]api.VecuCommandResponse, error) {
	vecuId, err := c.GetVecuId(ctx, vecuName)
	if err != nil {
		return nil, err
	}

	resp, err := c.Api.PutV1VecuVecuIdOrNamePartitionWithResponse(
		ctx,
		vecuId,
		vecuPartitionName,
		&api.PutV1VecuVecuIdOrNamePartitionParams{
			Cmd: cmd,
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
	case *api.CommandResponse:
		return []api.VecuCommandResponse{{DisplayName: castRes.DisplayName, Message: castRes.Message, StatusCode: castRes.StatusCode, VecuId: castRes.VecuId}}, nil
	case *api.ListCommandResponse:
		if len(*castRes) == 0 {
			return nil, fmt.Errorf("empty response list")
		}
		return *castRes, nil
	default:
		return nil, fmt.Errorf("unexpected response type: %T", castRes)
	}
}

// GetVecuPartitionState retrieves the podstatus of a vECU parition by its name.
// It returns the state e.g. RUNNING, SUCCEEDED etc. or an error if the request fails or if the state cannot be determined.
func (c *ApiClient) GetVecuPartitionState(ctx context.Context, vecuName string, partitionName string) (any, error) {
	resp, err := c.Api.GetV1VecuVecuIdOrNameWithResponse(ctx, vecuName)
	if err != nil {
		return "", err
	}

	respRes, err := resp.Result()
	if err != nil {
		return "", err
	}

	// Find the partition by name
	for _, partition := range *respRes.DevicePartitions {
		if partition.PartitionName == partitionName {
			return partition.K8sPodStatus.ValueByDiscriminator()
		}
	}
	return "", fmt.Errorf("partition %s not found in vECU %s", partitionName, vecuName)
}

func (c *ApiClient) expectVecuPartitionState(ctx context.Context, vecuName string, partitionName string, expectedState string) any {
	if expectedState != "RUNNING" && expectedState != "SUCCEEDED" {
		return fmt.Errorf("expected state must be either 'ACTIVE' or 'INACTIVE', got '%s'", expectedState)
	}
	state, err := c.GetVecuPartitionState(ctx, vecuName, partitionName)
	if err != nil {
		return err
	}

	switch stateType := state.(type) {
	case api.RUNNING:
		if expectedState == "RUNNING" {
			return nil
		}
		if stateType.Message != nil {
			return *stateType.Message
		}
		return "vecu partition in running state"
	case api.SUCCEEDED:
		if expectedState == "SUCCEEDED" {
			return nil
		}
		if stateType.Message != nil {
			return *stateType.Message
		}
		return "vecu partition in succeeded state"
	case api.UNKNOWN:
		if stateType.Message != nil {
			return *stateType.Message
		}
		return "vecu parition in unknown state"
	case api.PENDING:
		if stateType.Message != nil {
			return *stateType.Message
		}
		return "vecu partition in pending state"
	case api.FAILED:
		if stateType.Message != nil {
			return errors.New(*stateType.Message)
		}
		return errors.New("vecu partition in failed state")
	default:
		return errors.New("unknown error")
	}

}

// PollForVecuPartitionState polls the vECU partition status until it reaches the expected state.
func (c *ApiClient) PollForVecuPartitionState(ctx context.Context, vecuName string, partitionName string, expectedState string, updateMsg func(string)) error {
	for {
		time.Sleep(1 * time.Second)
		res := c.expectVecuPartitionState(ctx, vecuName, partitionName, expectedState)
		switch r := res.(type) {
		case string:
			updateMsg(r)
		case nil:
			return nil
		default:
			return res.(error)
		}
	}
}
