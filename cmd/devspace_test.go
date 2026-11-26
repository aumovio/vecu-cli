/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cmd

import (
	"testing"

	"github.com/aumovio/vecu-cli/internal/api"
	"github.com/stretchr/testify/require"
)

func TestDevspaceCommandsMetadata(t *testing.T) {
	require.Equal(t, "devspace", devspaceCmd.Use)
	require.NotEmpty(t, devspaceCmd.Short)

	require.Equal(t, "dev <vecuName>", devspacedevCmd.Use)
	require.NotEmpty(t, devspacedevCmd.Short)

	require.Contains(t, initCmd.Use, "init devcontainer")
	require.NotEmpty(t, initCmd.Short)

	require.Contains(t, initDeviceCmd.Use, "device")
	require.NotEmpty(t, initDeviceCmd.Short)
}

func TestDevspaceCommandsWiring(t *testing.T) {
	require.Contains(t, rootCmd.Commands(), devspaceCmd)
	require.Contains(t, devspaceCmd.Commands(), devspacedevCmd)
	require.Contains(t, devspaceCmd.Commands(), initCmd)
	require.Contains(t, initCmd.Commands(), initDeviceCmd)
}

func TestDevspaceCommandFlags(t *testing.T) {
	pipelineFlag := devspacedevCmd.Flags().Lookup("pipeline")
	require.NotNil(t, pipelineFlag)
	require.Equal(t, "p", pipelineFlag.Shorthand)
	require.Equal(t, "dev", pipelineFlag.DefValue)

	vecuFlagDevice := initDeviceCmd.Flags().Lookup("vecu")
	require.NotNil(t, vecuFlagDevice)
	require.Equal(t, "", vecuFlagDevice.DefValue)
}

func TestGetPartitionsFromVecuConfig(t *testing.T) {
	dataNoBastion := []byte("partitions:\n  - partitionName: linux\n    partitionType: licoos\n")
	partitions, err := getPartitionsFromVecuConfig(dataNoBastion)
	require.NoError(t, err)
	require.Len(t, partitions, 2)
	require.Equal(t, "linux", partitions[0].Name)
	require.Equal(t, "bastion", partitions[1].Name)

	dataWithBastion := []byte("partitions:\n  - partitionName: bastion\n    partitionType: bastion\n")
	partitions, err = getPartitionsFromVecuConfig(dataWithBastion)
	require.NoError(t, err)
	require.Len(t, partitions, 1)

	_, err = getPartitionsFromVecuConfig([]byte("partitions: ["))
	require.Error(t, err)
}

func TestConvertDevicePartitions(t *testing.T) {
	input := []api.DevicePartition{{PartitionName: "linux", PartitionType: "licoos"}, {PartitionName: "android", PartitionType: "acoos"}}
	partitions := convertDevicePartitions(input)
	require.Len(t, partitions, 2)
	require.Equal(t, "linux", partitions[0].Name)
	require.Equal(t, "acoos", partitions[1].Type)
}
