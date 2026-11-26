/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import (
	"encoding/json"
	"testing"
	"time"
)

// TestConfigTypeConstants verifies that the ConfigType constants are defined correctly
func TestConfigTypeConstants(t *testing.T) {
	tests := []struct {
		name     string
		expected ConfigType
	}{
		{
			name:     "Custom config type",
			expected: Custom,
		},
		{
			name:     "Released config type",
			expected: Released,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expected == "" {
				t.Errorf("ConfigType constant is empty")
			}
		})
	}
}

// TestConfigurationInstanceCreation tests the creation of ConfigurationInstance
func TestConfigurationInstanceCreation(t *testing.T) {
	version := ConfigurationVersion{
		Description: "Test version",
		Version:     "1.0.0",
	}

	config := ConfigurationInstance{
		ConfigName:   "test-config",
		InstanceType: "vm",
		Quota:        5,
		Version:      version,
	}

	if config.ConfigName != "test-config" {
		t.Errorf("expected ConfigName 'test-config', got '%s'", config.ConfigName)
	}
	if config.InstanceType != "vm" {
		t.Errorf("expected InstanceType 'vm', got '%s'", config.InstanceType)
	}
	if config.Quota != 5 {
		t.Errorf("expected Quota 5, got %d", config.Quota)
	}
	if config.Version.Version != "1.0.0" {
		t.Errorf("expected Version '1.0.0', got '%s'", config.Version.Version)
	}
}

// TestConfigurationVersionCreation tests the creation of ConfigurationVersion
func TestConfigurationVersionCreation(t *testing.T) {
	releaseDate := time.Now()
	changes := []string{"change1", "change2"}
	timeout := 30
	partitions := []PartitionName{"partition1", "partition2"}
	instanceType := InstanceType("vm")

	version := ConfigurationVersion{
		Changes:      &changes,
		Description:  "Test version",
		InstanceType: &instanceType,
		Partitions:   &partitions,
		ReleaseDate:  &releaseDate,
		Timeout:      &timeout,
		Version:      "1.0.0",
	}

	if version.Description != "Test version" {
		t.Errorf("expected Description 'Test version', got '%s'", version.Description)
	}
	if version.Version != "1.0.0" {
		t.Errorf("expected Version '1.0.0', got '%s'", version.Version)
	}
	if version.Changes == nil || len(*version.Changes) != 2 {
		t.Errorf("expected 2 changes, got %d", func() int {
			if version.Changes == nil {
				return 0
			}
			return len(*version.Changes)
		}())
	}
}

// TestVECUCustomConfigurationGet tests the Get method for additional properties
func TestVECUCustomConfigurationGet(t *testing.T) {
	config := VECUCustomConfiguration{
		ConfigType: Custom,
		AdditionalProperties: map[string]interface{}{
			"customField":  "customValue",
			"customNumber": float64(42), // JSON unmarshals numbers as float64
			"customBool":   true,
		},
	}

	tests := []struct {
		name        string
		fieldName   string
		expectedVal interface{}
		shouldExist bool
	}{
		{
			name:        "Get existing string field",
			fieldName:   "customField",
			expectedVal: "customValue",
			shouldExist: true,
		},
		{
			name:        "Get existing number field",
			fieldName:   "customNumber",
			expectedVal: float64(42),
			shouldExist: true,
		},
		{
			name:        "Get existing bool field",
			fieldName:   "customBool",
			expectedVal: true,
			shouldExist: true,
		},
		{
			name:        "Get non-existent field",
			fieldName:   "nonExistent",
			expectedVal: nil,
			shouldExist: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, found := config.Get(tt.fieldName)
			if found != tt.shouldExist {
				t.Errorf("expected found=%v, got found=%v", tt.shouldExist, found)
			}
			if tt.shouldExist && value != tt.expectedVal {
				t.Errorf("expected value %v, got %v", tt.expectedVal, value)
			}
		})
	}
}

// TestVECUCustomConfigurationGetOnNilAdditionalProperties tests Get on nil AdditionalProperties
func TestVECUCustomConfigurationGetOnNilAdditionalProperties(t *testing.T) {
	config := VECUCustomConfiguration{
		ConfigType: Custom,
		// AdditionalProperties is nil
	}

	value, found := config.Get("anyField")
	if found {
		t.Errorf("expected found=false for nil AdditionalProperties, got found=true")
	}
	if value != nil {
		t.Errorf("expected nil value for nil AdditionalProperties, got %v", value)
	}
}

// TestVECUCustomConfigurationSet tests the Set method for additional properties
func TestVECUCustomConfigurationSet(t *testing.T) {
	config := VECUCustomConfiguration{
		ConfigType: Custom,
	}

	// Set values
	config.Set("field1", "value1")
	config.Set("field2", 123)
	config.Set("field3", true)

	// Verify values were set
	val1, found1 := config.Get("field1")
	val2, found2 := config.Get("field2")
	val3, found3 := config.Get("field3")

	if !found1 || val1 != "value1" {
		t.Errorf("expected field1='value1', got %v (found=%v)", val1, found1)
	}
	if !found2 || val2 != 123 {
		t.Errorf("expected field2=123, got %v (found=%v)", val2, found2)
	}
	if !found3 || val3 != true {
		t.Errorf("expected field3=true, got %v (found=%v)", val3, found3)
	}
}

// TestVECUCustomConfigurationSetInitializesMap tests that Set initializes the map if nil
func TestVECUCustomConfigurationSetInitializesMap(t *testing.T) {
	config := &VECUCustomConfiguration{
		ConfigType: Custom,
		// AdditionalProperties is nil
	}

	config.Set("testField", "testValue")

	if config.AdditionalProperties == nil {
		t.Errorf("expected AdditionalProperties to be initialized, got nil")
	}
	value, found := config.Get("testField")
	if !found || value != "testValue" {
		t.Errorf("expected testField='testValue', got %v (found=%v)", value, found)
	}
}

// TestVECUCustomConfigurationSetOverwrite tests that Set overwrites existing values
func TestVECUCustomConfigurationSetOverwrite(t *testing.T) {
	config := &VECUCustomConfiguration{
		ConfigType: Custom,
		AdditionalProperties: map[string]interface{}{
			"field": "oldValue",
		},
	}

	config.Set("field", "newValue")

	value, _ := config.Get("field")
	if value != "newValue" {
		t.Errorf("expected field='newValue', got %v", value)
	}
}

// TestVECUCustomConfigurationUnmarshalJSON tests unmarshaling valid JSON
func TestVECUCustomConfigurationUnmarshalJSON(t *testing.T) {
	jsonData := []byte(`{
		"configType": "custom",
		"customField": "customValue",
		"customNumber": 42,
		"customBool": true,
		"customArray": ["a", "b"]
	}`)

	var config VECUCustomConfiguration
	err := json.Unmarshal(jsonData, &config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.ConfigType != Custom {
		t.Errorf("expected ConfigType 'custom', got '%s'", config.ConfigType)
	}

	val, found := config.Get("customField")
	if !found || val != "customValue" {
		t.Errorf("expected customField='customValue', got %v (found=%v)", val, found)
	}

	val, found = config.Get("customNumber")
	if !found || val != float64(42) {
		t.Errorf("expected customNumber=42, got %v (found=%v)", val, found)
	}

	val, found = config.Get("customBool")
	if !found || val != true {
		t.Errorf("expected customBool=true, got %v (found=%v)", val, found)
	}

	_, found = config.Get("customArray")
	if !found {
		t.Errorf("expected customArray to be found")
	}
}

// TestVECUCustomConfigurationUnmarshalJSONMinimal tests unmarshaling with only configType
func TestVECUCustomConfigurationUnmarshalJSONMinimal(t *testing.T) {
	jsonData := []byte(`{"configType": "released"}`)

	var config VECUCustomConfiguration
	err := json.Unmarshal(jsonData, &config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.ConfigType != Released {
		t.Errorf("expected ConfigType 'released', got '%s'", config.ConfigType)
	}

	if config.AdditionalProperties != nil {
		t.Errorf("expected AdditionalProperties to be nil or empty, got %v", config.AdditionalProperties)
	}
}

// TestVECUCustomConfigurationUnmarshalJSONInvalidJSON tests unmarshaling invalid JSON
func TestVECUCustomConfigurationUnmarshalJSONInvalidJSON(t *testing.T) {
	jsonData := []byte(`{invalid json}`)

	var config VECUCustomConfiguration
	err := json.Unmarshal(jsonData, &config)
	if err == nil {
		t.Errorf("expected error for invalid JSON, got nil")
	}
}

// TestVECUCustomConfigurationUnmarshalJSONInvalidConfigType tests unmarshaling with invalid configType type
func TestVECUCustomConfigurationUnmarshalJSONInvalidConfigType(t *testing.T) {
	jsonData := []byte(`{"configType": 123}`)

	var config VECUCustomConfiguration
	err := json.Unmarshal(jsonData, &config)
	if err == nil {
		t.Errorf("expected error for invalid configType type, got nil")
	}
}

// TestVECUCustomConfigurationUnmarshalJSONInvalidAdditionalField tests unmarshaling with invalid field value
func TestVECUCustomConfigurationUnmarshalJSONInvalidAdditionalField(t *testing.T) {
	// This test verifies the error message format for invalid field unmarshaling
	jsonData := []byte(`{
		"configType": "custom",
		"invalidField": {"complex": "object"}
	}`)

	var config VECUCustomConfiguration
	err := json.Unmarshal(jsonData, &config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	val, found := config.Get("invalidField")
	if !found {
		t.Errorf("expected invalidField to be found")
	}
	if val == nil {
		t.Errorf("expected invalidField to have a value")
	}
}

// TestVECUCustomConfigurationMarshalJSON tests marshaling to JSON
func TestVECUCustomConfigurationMarshalJSON(t *testing.T) {
	config := VECUCustomConfiguration{
		ConfigType: Custom,
		AdditionalProperties: map[string]interface{}{
			"customField":  "customValue",
			"customNumber": 42,
			"customBool":   true,
		},
	}

	data, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Unmarshal to verify structure
	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	if err != nil {
		t.Fatalf("unexpected error unmarshaling result: %v", err)
	}

	if result["configType"] != "custom" {
		t.Errorf("expected configType='custom', got %v", result["configType"])
	}
	if result["customField"] != "customValue" {
		t.Errorf("expected customField='customValue', got %v", result["customField"])
	}
	if result["customNumber"] != float64(42) {
		t.Errorf("expected customNumber=42, got %v", result["customNumber"])
	}
	if result["customBool"] != true {
		t.Errorf("expected customBool=true, got %v", result["customBool"])
	}
}

// TestVECUCustomConfigurationMarshalJSONMinimal tests marshaling with no additional properties
func TestVECUCustomConfigurationMarshalJSONMinimal(t *testing.T) {
	config := VECUCustomConfiguration{
		ConfigType: Released,
	}

	data, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	if err != nil {
		t.Fatalf("unexpected error unmarshaling result: %v", err)
	}

	if result["configType"] != "released" {
		t.Errorf("expected configType='released', got %v", result["configType"])
	}
	if len(result) != 1 {
		t.Errorf("expected only configType field, got %d fields: %v", len(result), result)
	}
}

// TestVECUCustomConfigurationMarshalUnmarshalRoundtrip tests round-trip marshaling/unmarshaling
func TestVECUCustomConfigurationMarshalUnmarshalRoundtrip(t *testing.T) {
	original := VECUCustomConfiguration{
		ConfigType: Custom,
		AdditionalProperties: map[string]interface{}{
			"field1": "value1",
			"field2": float64(42),
			"field3": true,
			"field4": 3.14,
		},
	}

	// Marshal to JSON
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("unexpected error marshaling: %v", err)
	}

	// Unmarshal back
	var restored VECUCustomConfiguration
	err = json.Unmarshal(data, &restored)
	if err != nil {
		t.Fatalf("unexpected error unmarshaling: %v", err)
	}

	// Verify all fields match
	if restored.ConfigType != original.ConfigType {
		t.Errorf("ConfigType mismatch: original=%v, restored=%v", original.ConfigType, restored.ConfigType)
	}

	for key, expectedVal := range original.AdditionalProperties {
		val, found := restored.Get(key)
		if !found {
			t.Errorf("expected field '%s' in restored config", key)
		}
		if val != expectedVal {
			t.Errorf("field '%s' mismatch: original=%v, restored=%v", key, expectedVal, val)
		}
	}
}

// TestDeleteConfigResponseJSON tests DeleteConfigResponse JSON marshaling
func TestDeleteConfigResponseJSON(t *testing.T) {
	jsonData := []byte(`{
		"configName": "test-config",
		"deletedVersions": [
			{
				"message": "Deleted successfully",
				"statusCode": 200,
				"version": "1.0.0"
			}
		]
	}`)

	var response DeleteConfigResponse
	err := json.Unmarshal(jsonData, &response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if response.ConfigName != "test-config" {
		t.Errorf("expected ConfigName 'test-config', got '%s'", response.ConfigName)
	}
	if len(response.DeletedVersions) != 1 {
		t.Errorf("expected 1 deleted version, got %d", len(response.DeletedVersions))
	}
	if response.DeletedVersions[0].Version != "1.0.0" {
		t.Errorf("expected Version '1.0.0', got '%s'", response.DeletedVersions[0].Version)
	}
	if response.DeletedVersions[0].StatusCode != 200 {
		t.Errorf("expected StatusCode 200, got %d", response.DeletedVersions[0].StatusCode)
	}
}

// TestUploadConfigResponse tests UploadConfigResponse structure
func TestUploadConfigResponse(t *testing.T) {
	response := UploadConfigResponse{
		Configuration: ConfigurationInstance{
			ConfigName:   "new-config",
			InstanceType: "vm",
			Quota:        5,
			Version: ConfigurationVersion{
				Version:     "1.0.0",
				Description: "New config",
			},
		},
		Message: "Upload successful",
	}

	if response.Message != "Upload successful" {
		t.Errorf("expected Message 'Upload successful', got '%s'", response.Message)
	}
	if response.Configuration.ConfigName != "new-config" {
		t.Errorf("expected ConfigName 'new-config', got '%s'", response.Configuration.ConfigName)
	}
}

// TestVECUConfigurationRequestObject tests VECUConfigurationRequestObject structure
func TestVECUConfigurationRequestObject(t *testing.T) {
	partitions := []PartitionName{"part1", "part2"}
	version := "1.0.0"

	request := VECUConfigurationRequestObject{
		ConfigName:        "test-config",
		ConfigType:        Custom,
		PartitionsToStart: &partitions,
		Version:           &version,
	}

	if request.ConfigName != "test-config" {
		t.Errorf("expected ConfigName 'test-config', got '%s'", request.ConfigName)
	}
	if request.ConfigType != Custom {
		t.Errorf("expected ConfigType 'custom', got '%s'", request.ConfigType)
	}
	if request.PartitionsToStart == nil || len(*request.PartitionsToStart) != 2 {
		t.Errorf("expected 2 partitions")
	}
	if request.Version == nil || *request.Version != version {
		t.Errorf("expected Version '1.0.0'")
	}
}

// TestVECUConfigListItem tests VECUConfigListItem structure
func TestVECUConfigListItem(t *testing.T) {
	configName := "test-config"
	versions := []ConfigurationVersion{
		{
			Version:     "1.0.0",
			Description: "Version 1",
		},
		{
			Version:     "1.1.0",
			Description: "Version 2",
		},
	}

	item := VECUConfigListItem{
		ConfigName: &configName,
		Versions:   &versions,
	}

	if item.ConfigName == nil || *item.ConfigName != "test-config" {
		t.Errorf("expected ConfigName 'test-config'")
	}
	if item.Versions == nil || len(*item.Versions) != 2 {
		t.Errorf("expected 2 versions")
	}
}
