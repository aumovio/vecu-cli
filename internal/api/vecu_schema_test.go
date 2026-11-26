/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import (
	"encoding/json"
	"testing"
	"time"
)

// --- Constants ---

func TestAccessTokenResponseTokenType_Constants(t *testing.T) {
	if Bearer != "bearer" {
		t.Errorf("expected Bearer='bearer', got %q", Bearer)
	}
	if Static != "static" {
		t.Errorf("expected Static='static', got %q", Static)
	}
}

func TestActionType_Constants(t *testing.T) {
	if ActionTypeCancel != "cancel" {
		t.Errorf("expected ActionTypeCancel='cancel', got %q", ActionTypeCancel)
	}
	if ActionTypeExtend != "extend" {
		t.Errorf("expected ActionTypeExtend='extend', got %q", ActionTypeExtend)
	}
	if ActionTypeSet != "set" {
		t.Errorf("expected ActionTypeSet='set', got %q", ActionTypeSet)
	}
}

func TestCmdParameter_Constants(t *testing.T) {
	tests := []struct{ got, want CmdParameter }{
		{CmdParameterAdd, "add"},
		{CmdParameterRemove, "remove"},
		{CmdParameterSchedule, "schedule"},
		{CmdParameterSet, "set"},
		{CmdParameterStart, "start"},
		{CmdParameterStop, "stop"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("expected %q, got %q", tt.want, tt.got)
		}
	}
}

func TestPartitionStatusResponse_Constants(t *testing.T) {
	if Active != "Active" {
		t.Errorf("expected Active='Active', got %q", Active)
	}
	if Inactive != "Inactive" {
		t.Errorf("expected Inactive='Inactive', got %q", Inactive)
	}
}

func TestTaskType_Constants(t *testing.T) {
	tests := []struct{ got, want TaskType }{
		{TaskTypeCancel, "cancel"},
		{TaskTypeExtend, "extend"},
		{TaskTypeStart, "start"},
		{TaskTypeStop, "stop"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("expected %q, got %q", tt.want, tt.got)
		}
	}
}

func TestVecuTaskParameter_Constants(t *testing.T) {
	tests := []struct{ got, want VecuTaskParameter }{
		{VecuTaskParameterCancel, "cancel"},
		{VecuTaskParameterExtend, "extend"},
		{VecuTaskParameterStart, "start"},
		{VecuTaskParameterStop, "stop"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("expected %q, got %q", tt.want, tt.got)
		}
	}
}

func TestVmCmdParameter_Constants(t *testing.T) {
	tests := []struct{ got, want VmCmdParameter }{
		{VmCmdParameterProtect, "protect"},
		{VmCmdParameterRefresh, "refresh"},
		{VmCmdParameterSchedule, "schedule"},
		{VmCmdParameterStart, "start"},
		{VmCmdParameterStop, "stop"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("expected %q, got %q", tt.want, tt.got)
		}
	}
}

func TestVMStatus_Constants(t *testing.T) {
	tests := []struct{ got, want VMStatus }{
		{VMStatusPending, "pending"},
		{VMStatusRunning, "running"},
		{VMStatusShuttingDown, "shutting-down"},
		{VMStatusStopped, "stopped"},
		{VMStatusStopping, "stopping"},
		{VMStatusTerminated, "terminated"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("expected %q, got %q", tt.want, tt.got)
		}
	}
}

func TestVmTaskParameter_Constants(t *testing.T) {
	tests := []struct{ got, want VmTaskParameter }{
		{VmTaskParameterCancel, "cancel"},
		{VmTaskParameterDisable, "disable"},
		{VmTaskParameterEnable, "enable"},
		{VmTaskParameterExtend, "extend"},
		{VmTaskParameterStart, "start"},
		{VmTaskParameterStop, "stop"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("expected %q, got %q", tt.want, tt.got)
		}
	}
}

func TestEmptyStringConstants(t *testing.T) {
	if VECUStatusResponseEstimatedStop1Empty != "" {
		t.Errorf("expected VECUStatusResponseEstimatedStop1Empty to be empty string, got %q", VECUStatusResponseEstimatedStop1Empty)
	}
	if VmStatusResponseEstimatedStop1Empty != "" {
		t.Errorf("expected VmStatusResponseEstimatedStop1Empty to be empty string, got %q", VmStatusResponseEstimatedStop1Empty)
	}
	if Empty != "" {
		t.Errorf("expected Empty to be empty string, got %q", Empty)
	}
}

// --- CreateVECUObject_Configuration ---

func TestCreateVECUObject_Configuration_FromAndAsVECUConfigurationRequestObject(t *testing.T) {
	version := "1.0.0"
	req := VECUConfigurationRequestObject{
		ConfigName: "my-config",
		Version:    &version,
	}
	var c CreateVECUObject_Configuration
	if err := c.FromVECUConfigurationRequestObject(req); err != nil {
		t.Fatalf("FromVECUConfigurationRequestObject error: %v", err)
	}
	got, err := c.AsVECUConfigurationRequestObject()
	if err != nil {
		t.Fatalf("AsVECUConfigurationRequestObject error: %v", err)
	}
	if got.ConfigType != "released" {
		t.Errorf("expected ConfigType 'released', got %q", got.ConfigType)
	}
	if got.ConfigName != "my-config" {
		t.Errorf("expected ConfigName 'my-config', got %q", got.ConfigName)
	}
}

func TestCreateVECUObject_Configuration_FromAndAsVECUCustomConfiguration(t *testing.T) {
	custom := VECUCustomConfiguration{
		AdditionalProperties: map[string]interface{}{"key": "value"},
	}
	var c CreateVECUObject_Configuration
	if err := c.FromVECUCustomConfiguration(custom); err != nil {
		t.Fatalf("FromVECUCustomConfiguration error: %v", err)
	}
	got, err := c.AsVECUCustomConfiguration()
	if err != nil {
		t.Fatalf("AsVECUCustomConfiguration error: %v", err)
	}
	if got.ConfigType != "custom" {
		t.Errorf("expected ConfigType 'custom', got %q", got.ConfigType)
	}
}

func TestCreateVECUObject_Configuration_Discriminator(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(*CreateVECUObject_Configuration) error
		expected string
	}{
		{
			name: "released",
			setup: func(c *CreateVECUObject_Configuration) error {
				return c.FromVECUConfigurationRequestObject(VECUConfigurationRequestObject{})
			},
			expected: "released",
		},
		{
			name: "custom",
			setup: func(c *CreateVECUObject_Configuration) error {
				return c.FromVECUCustomConfiguration(VECUCustomConfiguration{})
			},
			expected: "custom",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CreateVECUObject_Configuration
			if err := tt.setup(&c); err != nil {
				t.Fatalf("setup error: %v", err)
			}
			disc, err := c.Discriminator()
			if err != nil {
				t.Fatalf("Discriminator error: %v", err)
			}
			if disc != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, disc)
			}
		})
	}
}

func TestCreateVECUObject_Configuration_ValueByDiscriminator(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*CreateVECUObject_Configuration) error
	}{
		{
			name: "released",
			setup: func(c *CreateVECUObject_Configuration) error {
				return c.FromVECUConfigurationRequestObject(VECUConfigurationRequestObject{})
			},
		},
		{
			name: "custom",
			setup: func(c *CreateVECUObject_Configuration) error {
				return c.FromVECUCustomConfiguration(VECUCustomConfiguration{})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CreateVECUObject_Configuration
			if err := tt.setup(&c); err != nil {
				t.Fatalf("setup error: %v", err)
			}
			val, err := c.ValueByDiscriminator()
			if err != nil {
				t.Fatalf("ValueByDiscriminator error: %v", err)
			}
			if val == nil {
				t.Error("expected non-nil value")
			}
		})
	}
}

func TestCreateVECUObject_Configuration_ValueByDiscriminator_Unknown(t *testing.T) {
	raw := []byte(`{"configType":"unknown"}`)
	var c CreateVECUObject_Configuration
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	_, err := c.ValueByDiscriminator()
	if err == nil {
		t.Error("expected error for unknown discriminator")
	}
}

func TestCreateVECUObject_Configuration_MarshalUnmarshalJSON(t *testing.T) {
	var c CreateVECUObject_Configuration
	if err := c.FromVECUConfigurationRequestObject(VECUConfigurationRequestObject{ConfigName: "test"}); err != nil {
		t.Fatalf("FromVECUConfigurationRequestObject error: %v", err)
	}
	b, err := json.Marshal(&c)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var c2 CreateVECUObject_Configuration
	if err := json.Unmarshal(b, &c2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	disc, err := c2.Discriminator()
	if err != nil {
		t.Fatalf("Discriminator error: %v", err)
	}
	if disc != "released" {
		t.Errorf("expected discriminator 'released', got %q", disc)
	}
}

func TestCreateVECUObject_Configuration_MergeVECUConfigurationRequestObject(t *testing.T) {
	version := "2.0.0"
	var c CreateVECUObject_Configuration
	if err := c.FromVECUConfigurationRequestObject(VECUConfigurationRequestObject{ConfigName: "original"}); err != nil {
		t.Fatalf("FromVECUConfigurationRequestObject error: %v", err)
	}
	if err := c.MergeVECUConfigurationRequestObject(VECUConfigurationRequestObject{ConfigName: "merged", Version: &version}); err != nil {
		t.Fatalf("MergeVECUConfigurationRequestObject error: %v", err)
	}
	got, err := c.AsVECUConfigurationRequestObject()
	if err != nil {
		t.Fatalf("AsVECUConfigurationRequestObject error: %v", err)
	}
	if got.ConfigType != "released" {
		t.Errorf("expected ConfigType 'released' after merge, got %q", got.ConfigType)
	}
}

func TestCreateVECUObject_Configuration_MergeVECUCustomConfiguration(t *testing.T) {
	var c CreateVECUObject_Configuration
	if err := c.FromVECUCustomConfiguration(VECUCustomConfiguration{}); err != nil {
		t.Fatalf("FromVECUCustomConfiguration error: %v", err)
	}
	if err := c.MergeVECUCustomConfiguration(VECUCustomConfiguration{AdditionalProperties: map[string]interface{}{"k": "v"}}); err != nil {
		t.Fatalf("MergeVECUCustomConfiguration error: %v", err)
	}
	got, err := c.AsVECUCustomConfiguration()
	if err != nil {
		t.Fatalf("AsVECUCustomConfiguration error: %v", err)
	}
	if got.ConfigType != "custom" {
		t.Errorf("expected ConfigType 'custom' after merge, got %q", got.ConfigType)
	}
}

// --- VECUStatusResponse_EstimatedStop ---

func TestVECUStatusResponse_EstimatedStop_FromAndAsTimestamp(t *testing.T) {
	ts := time.Date(2026, 1, 8, 16, 0, 0, 0, time.UTC)
	var e VECUStatusResponse_EstimatedStop
	if err := e.FromVECUStatusResponseEstimatedStop0(ts); err != nil {
		t.Fatalf("FromVECUStatusResponseEstimatedStop0 error: %v", err)
	}
	got, err := e.AsVECUStatusResponseEstimatedStop0()
	if err != nil {
		t.Fatalf("AsVECUStatusResponseEstimatedStop0 error: %v", err)
	}
	if !got.Equal(ts) {
		t.Errorf("expected %v, got %v", ts, got)
	}
}

func TestVECUStatusResponse_EstimatedStop_FromAndAsEmptyString(t *testing.T) {
	var e VECUStatusResponse_EstimatedStop
	if err := e.FromVECUStatusResponseEstimatedStop1(VECUStatusResponseEstimatedStop1Empty); err != nil {
		t.Fatalf("FromVECUStatusResponseEstimatedStop1 error: %v", err)
	}
	got, err := e.AsVECUStatusResponseEstimatedStop1()
	if err != nil {
		t.Fatalf("AsVECUStatusResponseEstimatedStop1 error: %v", err)
	}
	if got != VECUStatusResponseEstimatedStop1Empty {
		t.Errorf("expected empty string, got %q", got)
	}
}

func TestVECUStatusResponse_EstimatedStop_MarshalUnmarshalJSON(t *testing.T) {
	ts := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	var e VECUStatusResponse_EstimatedStop
	if err := e.FromVECUStatusResponseEstimatedStop0(ts); err != nil {
		t.Fatalf("FromVECUStatusResponseEstimatedStop0 error: %v", err)
	}
	b, err := json.Marshal(&e)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var e2 VECUStatusResponse_EstimatedStop
	if err := json.Unmarshal(b, &e2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	got, err := e2.AsVECUStatusResponseEstimatedStop0()
	if err != nil {
		t.Fatalf("AsVECUStatusResponseEstimatedStop0 error: %v", err)
	}
	if !got.Equal(ts) {
		t.Errorf("expected %v after round-trip, got %v", ts, got)
	}
}

func TestVECUStatusResponse_EstimatedStop_MergeTimestamp(t *testing.T) {
	ts1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ts2 := time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC)
	var e VECUStatusResponse_EstimatedStop
	if err := e.FromVECUStatusResponseEstimatedStop0(ts1); err != nil {
		t.Fatalf("FromVECUStatusResponseEstimatedStop0 error: %v", err)
	}
	// Merge should not error
	if err := e.MergeVECUStatusResponseEstimatedStop0(ts2); err != nil {
		t.Fatalf("MergeVECUStatusResponseEstimatedStop0 error: %v", err)
	}
}

func TestVECUStatusResponse_EstimatedStop_MergeEmptyString(t *testing.T) {
	var e VECUStatusResponse_EstimatedStop
	if err := e.FromVECUStatusResponseEstimatedStop1(VECUStatusResponseEstimatedStop1Empty); err != nil {
		t.Fatalf("FromVECUStatusResponseEstimatedStop1 error: %v", err)
	}
	// Merge should not error
	if err := e.MergeVECUStatusResponseEstimatedStop1(VECUStatusResponseEstimatedStop1Empty); err != nil {
		t.Fatalf("MergeVECUStatusResponseEstimatedStop1 error: %v", err)
	}
}

// --- VmStatusResponse_EstimatedStop ---

func TestVmStatusResponse_EstimatedStop_FromAndAsTimestamp(t *testing.T) {
	ts := time.Date(2026, 3, 15, 9, 30, 0, 0, time.UTC)
	var e VmStatusResponse_EstimatedStop
	if err := e.FromVmStatusResponseEstimatedStop0(ts); err != nil {
		t.Fatalf("FromVmStatusResponseEstimatedStop0 error: %v", err)
	}
	got, err := e.AsVmStatusResponseEstimatedStop0()
	if err != nil {
		t.Fatalf("AsVmStatusResponseEstimatedStop0 error: %v", err)
	}
	if !got.Equal(ts) {
		t.Errorf("expected %v, got %v", ts, got)
	}
}

func TestVmStatusResponse_EstimatedStop_FromAndAsEmptyString(t *testing.T) {
	var e VmStatusResponse_EstimatedStop
	if err := e.FromVmStatusResponseEstimatedStop1(VmStatusResponseEstimatedStop1Empty); err != nil {
		t.Fatalf("FromVmStatusResponseEstimatedStop1 error: %v", err)
	}
	got, err := e.AsVmStatusResponseEstimatedStop1()
	if err != nil {
		t.Fatalf("AsVmStatusResponseEstimatedStop1 error: %v", err)
	}
	if got != VmStatusResponseEstimatedStop1Empty {
		t.Errorf("expected empty string, got %q", got)
	}
}

func TestVmStatusResponse_EstimatedStop_MarshalUnmarshalJSON(t *testing.T) {
	ts := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	var e VmStatusResponse_EstimatedStop
	if err := e.FromVmStatusResponseEstimatedStop0(ts); err != nil {
		t.Fatalf("FromVmStatusResponseEstimatedStop0 error: %v", err)
	}
	b, err := json.Marshal(&e)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var e2 VmStatusResponse_EstimatedStop
	if err := json.Unmarshal(b, &e2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	got, err := e2.AsVmStatusResponseEstimatedStop0()
	if err != nil {
		t.Fatalf("AsVmStatusResponseEstimatedStop0 error: %v", err)
	}
	if !got.Equal(ts) {
		t.Errorf("expected %v after round-trip, got %v", ts, got)
	}
}

func TestVmStatusResponse_EstimatedStop_MergeTimestamp(t *testing.T) {
	ts1 := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	ts2 := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	var e VmStatusResponse_EstimatedStop
	if err := e.FromVmStatusResponseEstimatedStop0(ts1); err != nil {
		t.Fatalf("FromVmStatusResponseEstimatedStop0 error: %v", err)
	}
	if err := e.MergeVmStatusResponseEstimatedStop0(ts2); err != nil {
		t.Fatalf("MergeVmStatusResponseEstimatedStop0 error: %v", err)
	}
}

func TestVmStatusResponse_EstimatedStop_MergeEmptyString(t *testing.T) {
	var e VmStatusResponse_EstimatedStop
	if err := e.FromVmStatusResponseEstimatedStop1(VmStatusResponseEstimatedStop1Empty); err != nil {
		t.Fatalf("FromVmStatusResponseEstimatedStop1 error: %v", err)
	}
	if err := e.MergeVmStatusResponseEstimatedStop1(VmStatusResponseEstimatedStop1Empty); err != nil {
		t.Fatalf("MergeVmStatusResponseEstimatedStop1 error: %v", err)
	}
}

// --- VmStatusResponse_StartedAt ---

func TestVmStatusResponse_StartedAt_FromAndAsTimestamp(t *testing.T) {
	ts := time.Date(2026, 4, 7, 8, 0, 0, 0, time.UTC)
	var s VmStatusResponse_StartedAt
	if err := s.FromVmStatusResponseStartedAt0(ts); err != nil {
		t.Fatalf("FromVmStatusResponseStartedAt0 error: %v", err)
	}
	got, err := s.AsVmStatusResponseStartedAt0()
	if err != nil {
		t.Fatalf("AsVmStatusResponseStartedAt0 error: %v", err)
	}
	if !got.Equal(ts) {
		t.Errorf("expected %v, got %v", ts, got)
	}
}

func TestVmStatusResponse_StartedAt_FromAndAsEmptyString(t *testing.T) {
	var s VmStatusResponse_StartedAt
	if err := s.FromVmStatusResponseStartedAt1(Empty); err != nil {
		t.Fatalf("FromVmStatusResponseStartedAt1 error: %v", err)
	}
	got, err := s.AsVmStatusResponseStartedAt1()
	if err != nil {
		t.Fatalf("AsVmStatusResponseStartedAt1 error: %v", err)
	}
	if got != Empty {
		t.Errorf("expected empty string, got %q", got)
	}
}

func TestVmStatusResponse_StartedAt_MarshalUnmarshalJSON(t *testing.T) {
	ts := time.Date(2026, 4, 7, 14, 30, 0, 0, time.UTC)
	var s VmStatusResponse_StartedAt
	if err := s.FromVmStatusResponseStartedAt0(ts); err != nil {
		t.Fatalf("FromVmStatusResponseStartedAt0 error: %v", err)
	}
	b, err := json.Marshal(&s)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var s2 VmStatusResponse_StartedAt
	if err := json.Unmarshal(b, &s2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	got, err := s2.AsVmStatusResponseStartedAt0()
	if err != nil {
		t.Fatalf("AsVmStatusResponseStartedAt0 error: %v", err)
	}
	if !got.Equal(ts) {
		t.Errorf("expected %v after round-trip, got %v", ts, got)
	}
}

func TestVmStatusResponse_StartedAt_MergeTimestamp(t *testing.T) {
	ts1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ts2 := time.Date(2026, 6, 6, 6, 6, 6, 0, time.UTC)
	var s VmStatusResponse_StartedAt
	if err := s.FromVmStatusResponseStartedAt0(ts1); err != nil {
		t.Fatalf("FromVmStatusResponseStartedAt0 error: %v", err)
	}
	if err := s.MergeVmStatusResponseStartedAt0(ts2); err != nil {
		t.Fatalf("MergeVmStatusResponseStartedAt0 error: %v", err)
	}
}

func TestVmStatusResponse_StartedAt_MergeEmptyString(t *testing.T) {
	var s VmStatusResponse_StartedAt
	if err := s.FromVmStatusResponseStartedAt1(Empty); err != nil {
		t.Fatalf("FromVmStatusResponseStartedAt1 error: %v", err)
	}
	if err := s.MergeVmStatusResponseStartedAt1(Empty); err != nil {
		t.Fatalf("MergeVmStatusResponseStartedAt1 error: %v", err)
	}
}

// --- Struct creation ---

func TestAccessTokenResponse_Fields(t *testing.T) {
	expiry := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	r := AccessTokenResponse{
		AccessToken:          "tok",
		ClusterCACertificate: "cert",
		ClusterName:          "cluster",
		ClusterServerURL:     "https://example.com",
		Expiration:           expiry,
		Namespace:            "ns",
		TokenType:            Bearer,
	}
	if r.TokenType != Bearer {
		t.Errorf("expected TokenType Bearer, got %q", r.TokenType)
	}
	if !r.Expiration.Equal(expiry) {
		t.Errorf("expected expiry %v, got %v", expiry, r.Expiration)
	}
}

func TestScheduledTaskControl_Fields(t *testing.T) {
	delta := "30m"
	schedule := "in:2h"
	s := ScheduledTaskControl{
		Action:   ActionTypeSet,
		Delta:    &delta,
		Schedule: &schedule,
		Tasktype: TaskTypeStart,
	}
	if s.Action != ActionTypeSet {
		t.Errorf("expected Action ActionTypeSet, got %q", s.Action)
	}
	if s.Tasktype != TaskTypeStart {
		t.Errorf("expected Tasktype TaskTypeStart, got %q", s.Tasktype)
	}
	if s.Delta == nil || *s.Delta != delta {
		t.Errorf("expected Delta %q, got %v", delta, s.Delta)
	}
	if s.Schedule == nil || *s.Schedule != schedule {
		t.Errorf("expected Schedule %q, got %v", schedule, s.Schedule)
	}
}

func TestCreateVECUObject_Fields(t *testing.T) {
	var cfg CreateVECUObject_Configuration
	_ = cfg.FromVECUConfigurationRequestObject(VECUConfigurationRequestObject{ConfigName: "cfg"})
	obj := CreateVECUObject{
		Configuration: cfg,
		DisplayName:   "my-vecu",
	}
	if obj.DisplayName != "my-vecu" {
		t.Errorf("expected DisplayName 'my-vecu', got %q", obj.DisplayName)
	}
}
