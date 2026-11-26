/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func partitionNamesPtr(partitionNames []string) *[]PartitionName {
	if len(partitionNames) == 0 {
		return nil
	}
	return &partitionNames
}

func TestVECUConfigurationRequestObject_String(t *testing.T) {

	cases := []struct {
		name                string
		given_version       *Version
		expected_version    string
		given_partitions    *[]PartitionName
		expected_partitions string
	}{
		{
			name:                "with version and with partitions given",
			given_version:       strPtr("1.0.0"),
			expected_version:    "1.0.0",
			given_partitions:    partitionNamesPtr([]string{"acoos", "licoos"}),
			expected_partitions: "acoos, licoos",
		},
		{
			name:                "without version and without partitions given",
			given_version:       nil,
			expected_version:    "latest",
			given_partitions:    nil,
			expected_partitions: "all",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actualStr := VECUConfigurationRequestObject{
				ConfigName:        "TestConfig",
				Version:           c.given_version,
				PartitionsToStart: c.given_partitions,
			}.String()
			expectedStr := fmt.Sprintf(`
CONFIG:       TestConfig
VERSION:      %s
PARTITIONS:   %s`,
				c.expected_version,
				c.expected_partitions)
			assert.Equal(t, expectedStr, actualStr, "String representation should match expected output")
		})
	}
}
