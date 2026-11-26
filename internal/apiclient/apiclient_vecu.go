/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/aumovio/vecu-cli/internal/api"
)

type ValidationDetail struct {
	Type  string   `json:"type"`
	Loc   []string `json:"loc"`
	Msg   string   `json:"msg"`
	Input string   `json:"input"`
	Ctx   struct {
		MaxLength int `json:"max_length"`
	} `json:"ctx"`
}

type ValidationErrorResponse struct {
	Detail []ValidationDetail `json:"detail"`
}

// GetVecu retrieves the status of a vECU by its name or ID.
// It returns a pointer to the VECUStatusResponse or an error if the request fails.
func (c *ApiClient) GetVecu(ctx context.Context, vecuName string) (*api.VECUStatusResponse, error) {
	resp, err := c.Api.GetV1VecuVecuIdOrNameWithResponse(ctx, vecuName)
	if err != nil {
		return nil, err
	}
	return resp.Result()
}

// GetListVecus retrieves a list of vECUs.
// If sorted is true, the list will be sorted by display name.
// It returns a pointer to the ListVECUResponse or an error if the request fails.
func (c *ApiClient) GetListVecus(ctx context.Context, sorted bool) (*api.ListVECUResponse, error) {
	resp, err := c.Api.GetV1VecuWithResponse(ctx)
	if err != nil {
		return nil, err
	}
	return resp.Result(sorted)
}

// GetListVecuDisplayNames retrieves the display names of all vECUs.
// It returns a slice of strings containing the display names or an error if the request fails.
func (c *ApiClient) GetListVecuDisplayNames(ctx context.Context) ([]string, error) {
	vecuList, err := c.GetListVecus(ctx, false)
	if err != nil {
		return nil, err
	}

	var vecuDisplayNames []string

	for _, vecu := range *vecuList {
		vecuDisplayNames = append(vecuDisplayNames, vecu.DisplayName)
	}

	return vecuDisplayNames, nil
}

// GetVecuId retrieves the ID of a vECU by its display name.
// It returns the vECU ID as a string or an error if the vECU is not found.
func (c *ApiClient) GetVecuId(ctx context.Context, vecuName string) (string, error) {
	vecu, err := c.GetVecu(ctx, vecuName)
	if err != nil {
		return "", err
	}
	return vecu.VecuId, nil
}

// GetVecuEstimatedStop retrieves the EstimatedStop of a vECU by its display name.
// It returns the vECU EstimatedStop as a string or an error if the vECU is not found.
func (c *ApiClient) GetVecuEstimatedStop(ctx context.Context, vecuName string) (*api.VECUStatusResponse_EstimatedStop, error) {
	vecu, err := c.GetVecu(ctx, vecuName)
	if err != nil {
		return nil, err
	}
	return vecu.EstimatedStop, nil
}

// GetVecuState retrieves the state of a vECU by its name.
// It returns the state e.g. ACTIVE, INPROGRESS etc. or an error if the request fails or if the state cannot be determined.
func (c *ApiClient) GetVecuState(ctx context.Context, vecuName string) (any, error) {
	resp, err := c.Api.GetV1VecuVecuIdOrNameWithResponse(ctx, vecuName)
	if err != nil {
		return "", err
	}

	respRes, err := resp.Result()
	if err != nil {
		return "", err
	}

	stateRes, err := respRes.State.ValueByDiscriminator()
	if err != nil {
		return "", err
	}
	return stateRes, nil
}

// CreateVecu creates a new vECU with the provided configuration.
// It returns a pointer to the CreateVECUObjectResponse or an error if the request fails.
func (c *ApiClient) CreateVecu(ctx context.Context, vecu api.CreateVECUObject) (*api.CreateVECUObjectResponse, error) {
	resp, err := c.Api.PostV1VecuWithResponse(ctx, vecu)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() == 422 {
		var validationErr ValidationErrorResponse
		if err := json.Unmarshal(resp.Body, &validationErr); err != nil {
			return nil, fmt.Errorf("unprocessable entity: unable to parse error response")
		}

		if len(validationErr.Detail) > 0 {
			return nil, fmt.Errorf("validation error: %s", validationErr.Detail[0].Msg)
		}

		return nil, fmt.Errorf("validation error: unknown issue")
	}

	return resp.Result()
}

// DeleteVecu deletes a vECU by its name or ID.
// If force is true, it will force the deletion without confirmation.
// It returns a pointer to the CommandResponse or an error if the request fails.
func (c *ApiClient) DeleteVecu(ctx context.Context, vecuName string, force bool) (*api.CommandResponse, error) {
	resp, err := c.Api.DeleteV1VecuVecuIdOrNameWithResponse(
		ctx,
		vecuName,
		&api.DeleteV1VecuVecuIdOrNameParams{
			Force: func() *string {
				forceStr := "False"
				if force {
					forceStr = "True"
					return &forceStr
				}
				return &forceStr
			}(),
		},
	)

	if err != nil {
		return nil, err
	}
	return resp.Result()
}

// BulkDeleteVecu deletes multiple vECUs by their names or IDs.
// It returns a pointer to the DeleteListResponse or an error if the request fails.
func (c *ApiClient) BulkDeleteVecu(ctx context.Context, vecuNames []string) (*api.DeleteListResponse, error) {
	resp, err := c.Api.DeleteV1VecuWithResponse(
		ctx,
		api.DeleteListObject{
			VecuIdOrNames: vecuNames,
		},
	)

	if err != nil {
		return nil, err
	}

	return resp.Result()
}

// StartVecu starts a vECU by its name or ID.
// It returns a slice of VecuCommandResponse structs or an error if the request fails.
func (c *ApiClient) StartVecu(ctx context.Context, vecuName string) ([]api.VecuCommandResponse, error) {
	return c.triggerCommandEmptyBody(ctx, vecuName, api.CmdParameterStart, nil, nil)
}

// StopVecu stops a vECU by its name or ID.
// It returns a slice of VecuCommandResponse structs or an error if the request fails.
func (c *ApiClient) StopVecu(ctx context.Context, vecuName string) ([]api.VecuCommandResponse, error) {
	return c.triggerCommandEmptyBody(ctx, vecuName, api.CmdParameterStop, nil, nil)
}

// ScheduleVecu schedule a vECU by its name or ID.
// It returns a slice of CommandResponse structs or an error if the request fails.
func (c *ApiClient) ScheduleVecu(ctx context.Context, vecuName string, task *api.VecuTaskParameter, time *api.VecuTimeParameter) ([]api.VecuCommandResponse, error) {
	return c.triggerCommandEmptyBody(ctx, vecuName, api.CmdParameterSchedule, task, time)
}

// triggerCommandEmptyBody sends a command (start/stop/schdule) to a vECU instance.
// It returns a slice of VecuCommandResponse structs or an error if the request fails or the response is invalid.
func (c *ApiClient) triggerCommandEmptyBody(ctx context.Context, vecuName string, cmd api.CmdParameter, task *api.VecuTaskParameter, time *api.VecuTimeParameter) ([]api.VecuCommandResponse, error) {
	resp, err := c.Api.PutV1VecuVecuIdOrNameWithResponse(
		ctx,
		vecuName,
		&api.PutV1VecuVecuIdOrNameParams{
			Cmd:  cmd,
			Task: task,
			Time: time,
		},
		api.PutV1VecuVecuIdOrNameJSONRequestBody{
			Partitions: []api.PartitionName{},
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
	case *api.VecuCommandResponse:
		return []api.VecuCommandResponse{*castRes}, nil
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

// expectVecuState checks the state of a vECU and returns an error if it does not match the expected state.
// It supports "ACTIVE", and "INACTIVE" as expected states.
// If the vECU is in an unexpected state, it returns a message indicating the current state.
// If the vECU is in the expected state, it returns an nil.
// If the vECU is in an error state, it returns the error message.
func (c *ApiClient) expectVecuState(ctx context.Context, vecuName string, expectedState string) any {
	if expectedState != "ACTIVE" && expectedState != "INACTIVE" {
		return fmt.Errorf("expected state must be either 'ACTIVE' or 'INACTIVE', got '%s'", expectedState)
	}
	state, err := c.GetVecuState(ctx, vecuName)
	if err != nil {
		return err
	}

	switch stateType := state.(type) {
	case api.ACTIVE:
		if expectedState == "ACTIVE" {
			return nil
		}
		if stateType.Message != nil {
			return *stateType.Message
		}
		return "vecu in active state"
	case api.INACTIVE:
		if expectedState == "INACTIVE" {
			return nil
		}
		if stateType.Message != nil {
			return *stateType.Message
		}
		return "vecu in inactive state"
	case api.UNKNOWN:
		if stateType.Message != nil {
			return *stateType.Message
		}
		return "vecu in unknown state"
	case api.INPROGRESS:
		if stateType.Message != nil {
			return *stateType.Message
		}
		return "creation in progress"
	default:
		if stateType.(api.ERROR).Message != nil {
			return errors.New(*stateType.(api.ERROR).Message)
		}
		return errors.New("unknown error")
	}
}

// PollForVecuState polls the vECU status until it reaches the expected state.
func (c *ApiClient) PollForVecuState(ctx context.Context, vecuName string, expectedState string, updateMsg func(string)) error {
	for {
		time.Sleep(1 * time.Second)
		res := c.expectVecuState(ctx, vecuName, expectedState)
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

// PollForVecuDisappeared polls the vECU status until it is no longer found (HTTP 404).
// It returns nil if the vECU is successfully deleted or an error if the polling fails.
func (c *ApiClient) PollForVecuDisappeared(ctx context.Context, vecuName string) error {
	for {
		resp, err := c.Api.GetV1VecuVecuIdOrNameWithResponse(ctx, vecuName)
		if resp != nil {
			slog.Debug("GetV1VecuVecuIdOrNameWithResponse", "vecuName", vecuName, "body", string(resp.Body))
		}
		if err != nil {
			return err
		}

		if resp.StatusCode() == 404 {
			return nil
		}
		if resp.StatusCode() != 200 {
			return fmt.Errorf("failed to get vecu information: %s", resp.Status())
		}

		vecuStatusResponse := *resp.JSON200
		res, err := vecuStatusResponse.State.ValueByDiscriminator()
		if err != nil {
			return err
		}

		// Log current state but don't fail on it
		slog.Debug("vECU current state", "vecuName", vecuName, "state", fmt.Sprintf("%T", res))

		time.Sleep(1 * time.Second)
	}
}
