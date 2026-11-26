/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import (
	"testing"
	"time"
)

// --- VMConfigCreateRequestBlockDeviceMappingsEbsVolumeType constants ---

func TestVMConfigCreateRequest_EbsVolumeType_Constants(t *testing.T) {
	tests := []struct {
		got  VMConfigCreateRequestBlockDeviceMappingsEbsVolumeType
		want VMConfigCreateRequestBlockDeviceMappingsEbsVolumeType
	}{
		{Gp2, "gp2"},
		{Gp3, "gp3"},
		{Io1, "io1"},
		{Io2, "io2"},
		{Sc1, "sc1"},
		{St1, "st1"},
		{Standard, "standard"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("expected %q, got %q", tt.want, tt.got)
		}
	}
}

// --- CreateVMObject ---

func TestCreateVMObject_Fields(t *testing.T) {
	now := time.Now()
	desc := "test config"
	cfg := VMConfiguration{
		CreatedAt:    &now,
		Description:  &desc,
		EbsVolumes:   nil,
		ImageId:      "ami-12345",
		InstanceType: "t3.large",
	}
	obj := CreateVMObject{Config: cfg}
	if obj.Config.ImageId != "ami-12345" {
		t.Errorf("expected ImageId 'ami-12345', got %q", obj.Config.ImageId)
	}
	if obj.Config.InstanceType != "t3.large" {
		t.Errorf("expected InstanceType 't3.large', got %q", obj.Config.InstanceType)
	}
}

// --- CreateVMObjectResponse ---

func TestCreateVMObjectResponse_Fields(t *testing.T) {
	msg := "created"
	r := CreateVMObjectResponse{
		DisplayName: "my-vm",
		Message:     &msg,
		Status:      "pending",
	}
	if r.DisplayName != "my-vm" {
		t.Errorf("expected DisplayName 'my-vm', got %q", r.DisplayName)
	}
	if r.Status != "pending" {
		t.Errorf("expected Status 'pending', got %q", r.Status)
	}
	if r.Message == nil || *r.Message != msg {
		t.Errorf("expected Message %q, got %v", msg, r.Message)
	}
}

// --- DeleteVMListObject ---

func TestDeleteVMListObject_Fields(t *testing.T) {
	ids := []VmId{"vm-1", "vm-2", "vm-3"}
	d := DeleteVMListObject{VmIds: ids}
	if len(d.VmIds) != 3 {
		t.Errorf("expected 3 VmIds, got %d", len(d.VmIds))
	}
	if d.VmIds[0] != "vm-1" {
		t.Errorf("expected first VmId 'vm-1', got %q", d.VmIds[0])
	}
}

// --- VMConfiguration ---

func TestVMConfiguration_Fields(t *testing.T) {
	now := time.Now()
	desc := "my description"
	vols := []struct {
		DeviceName *string `json:"deviceName,omitempty"`
		VolumeSize *int    `json:"volumeSize,omitempty"`
		VolumeType *string `json:"volumeType,omitempty"`
	}(nil)
	cfg := VMConfiguration{
		CreatedAt:    &now,
		Description:  &desc,
		EbsVolumes:   vols,
		ImageId:      "ami-abc",
		InstanceType: "m5.xlarge",
		UpdatedAt:    &now,
	}
	if cfg.ImageId != "ami-abc" {
		t.Errorf("expected ImageId 'ami-abc', got %q", cfg.ImageId)
	}
	if cfg.InstanceType != "m5.xlarge" {
		t.Errorf("expected InstanceType 'm5.xlarge', got %q", cfg.InstanceType)
	}
	if cfg.Description == nil || *cfg.Description != desc {
		t.Errorf("expected Description %q, got %v", desc, cfg.Description)
	}
}

// --- VmConfigurationInstance ---

func TestVmConfigurationInstance_Fields(t *testing.T) {
	ver := VmConfigurationVersion{
		Description: "first release",
		Version:     "v1.0.0",
	}
	inst := VmConfigurationInstance{
		ConfigName: "my-vm-config",
		Quota:      10,
		Version:    ver,
	}
	if inst.ConfigName != "my-vm-config" {
		t.Errorf("expected ConfigName 'my-vm-config', got %q", inst.ConfigName)
	}
	if inst.Quota != 10 {
		t.Errorf("expected Quota 10, got %d", inst.Quota)
	}
	if inst.Version.Version != "v1.0.0" {
		t.Errorf("expected Version 'v1.0.0', got %q", inst.Version.Version)
	}
}

// --- VmConfigurationVersion ---

func TestVmConfigurationVersion_Fields(t *testing.T) {
	releaseDate := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	changes := []string{"initial release", "bug fix"}
	instanceType := "t3.medium"
	ver := VmConfigurationVersion{
		Changes:      &changes,
		Description:  "production config",
		InstanceType: &instanceType,
		ReleaseDate:  &releaseDate,
		Version:      "v2.0.0",
	}
	if ver.Description != "production config" {
		t.Errorf("expected Description 'production config', got %q", ver.Description)
	}
	if ver.Version != "v2.0.0" {
		t.Errorf("expected Version 'v2.0.0', got %q", ver.Version)
	}
	if ver.Changes == nil || len(*ver.Changes) != 2 {
		t.Errorf("expected 2 changes, got %v", ver.Changes)
	}
	if ver.InstanceType == nil || *ver.InstanceType != instanceType {
		t.Errorf("expected InstanceType %q, got %v", instanceType, ver.InstanceType)
	}
	if ver.ReleaseDate == nil || !ver.ReleaseDate.Equal(releaseDate) {
		t.Errorf("expected ReleaseDate %v, got %v", releaseDate, ver.ReleaseDate)
	}
}

// --- VMConfigVersionInfo ---

func TestVMConfigVersionInfo_Fields(t *testing.T) {
	valid := true
	info := VMConfigVersionInfo{
		ValidationStatus: &valid,
		Version:          "v3.0.0",
	}
	if info.Version != "v3.0.0" {
		t.Errorf("expected Version 'v3.0.0', got %q", info.Version)
	}
	if info.ValidationStatus == nil || !*info.ValidationStatus {
		t.Errorf("expected ValidationStatus=true, got %v", info.ValidationStatus)
	}
}

func TestVMConfigVersionInfo_NilValidationStatus(t *testing.T) {
	info := VMConfigVersionInfo{
		ValidationStatus: nil,
		Version:          "v0.1.0",
	}
	if info.ValidationStatus != nil {
		t.Errorf("expected ValidationStatus=nil, got %v", info.ValidationStatus)
	}
}

// --- VMStatusResponse ---

func TestVMStatusResponse_Fields(t *testing.T) {
	msg := "all good"
	details := map[string]interface{}{"key": "val"}
	r := VMStatusResponse{
		Details: &details,
		Message: &msg,
		Status:  "running",
		VmId:    "vm-xyz",
	}
	if r.VmId != "vm-xyz" {
		t.Errorf("expected VmId 'vm-xyz', got %q", r.VmId)
	}
	if r.Status != "running" {
		t.Errorf("expected Status 'running', got %q", r.Status)
	}
}

// --- VmUploadConfigResponse ---

func TestVmUploadConfigResponse_Fields(t *testing.T) {
	inst := VmConfigurationInstance{
		ConfigName: "config-a",
		Quota:      5,
		Version:    VmConfigurationVersion{Description: "v1", Version: "v1.0.0"},
	}
	r := VmUploadConfigResponse{
		Configuration: inst,
		Message:       "uploaded",
	}
	if r.Message != "uploaded" {
		t.Errorf("expected Message 'uploaded', got %q", r.Message)
	}
	if r.Configuration.ConfigName != "config-a" {
		t.Errorf("expected ConfigName 'config-a', got %q", r.Configuration.ConfigName)
	}
}

// --- DeleteVMListResponse ---

func TestDeleteVMListResponse_Fields(t *testing.T) {
	r := DeleteVMListResponse{
		Deleted: []VmId{"vm-1", "vm-2"},
		Failed:  nil,
	}
	if len(r.Deleted) != 2 {
		t.Errorf("expected 2 deleted VMs, got %d", len(r.Deleted))
	}
}

// --- VMConfigListItem ---

func TestVMConfigListItem_Fields(t *testing.T) {
	configName := ConfigName("my-config")
	versions := []VMConfigVersionInfo{{Version: "v1.0.0"}}
	item := VMConfigListItem{
		ConfigName: &configName,
		ImageId:    nil,
		Versions:   &versions,
	}
	if item.ConfigName == nil || *item.ConfigName != "my-config" {
		t.Errorf("expected ConfigName 'my-config', got %v", item.ConfigName)
	}
	if item.Versions == nil || len(*item.Versions) != 1 {
		t.Errorf("expected 1 version, got %v", item.Versions)
	}
}
