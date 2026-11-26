/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import (
	"encoding/json"
	"testing"
)

// --- CONTAINERState: MarshalJSON / UnmarshalJSON ---

func TestCONTAINERState_MarshalUnmarshalJSON(t *testing.T) {
	var s CONTAINERState
	if err := s.FromRUNNING(RUNNING{}); err != nil {
		t.Fatalf("FromRUNNING error: %v", err)
	}
	b, err := json.Marshal(&s)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var s2 CONTAINERState
	if err := json.Unmarshal(b, &s2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	disc, err := s2.Discriminator()
	if err != nil {
		t.Fatalf("Discriminator error: %v", err)
	}
	if disc != "Running" {
		t.Errorf("expected discriminator 'Running', got %q", disc)
	}
}

// --- CONTAINERState: Merge variants ---

func TestCONTAINERState_MergeWAITING(t *testing.T) {
	color := "yellow"
	var s CONTAINERState
	if err := s.FromWAITING(WAITING{}); err != nil {
		t.Fatalf("FromWAITING error: %v", err)
	}
	if err := s.MergeWAITING(WAITING{Color: &color}); err != nil {
		t.Fatalf("MergeWAITING error: %v", err)
	}
	got, err := s.AsWAITING()
	if err != nil {
		t.Fatalf("AsWAITING error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Waiting" {
		t.Errorf("expected Ui 'Waiting' after merge, got %q", got.Ui)
	}
}

func TestCONTAINERState_MergeTERMINATED(t *testing.T) {
	color := "red"
	var s CONTAINERState
	if err := s.FromTERMINATED(TERMINATED{}); err != nil {
		t.Fatalf("FromTERMINATED error: %v", err)
	}
	if err := s.MergeTERMINATED(TERMINATED{Color: &color}); err != nil {
		t.Fatalf("MergeTERMINATED error: %v", err)
	}
	got, err := s.AsTERMINATED()
	if err != nil {
		t.Fatalf("AsTERMINATED error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Terminated" {
		t.Errorf("expected Ui 'Terminated' after merge, got %q", got.Ui)
	}
}

func TestCONTAINERState_MergeUNKNOWN(t *testing.T) {
	color := "gray"
	var s CONTAINERState
	if err := s.FromUNKNOWN(UNKNOWN{}); err != nil {
		t.Fatalf("FromUNKNOWN error: %v", err)
	}
	if err := s.MergeUNKNOWN(UNKNOWN{Color: &color}); err != nil {
		t.Fatalf("MergeUNKNOWN error: %v", err)
	}
	got, err := s.AsUNKNOWN()
	if err != nil {
		t.Fatalf("AsUNKNOWN error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Unknown" {
		t.Errorf("expected Ui 'Unknown' after merge, got %q", got.Ui)
	}
}

// --- OVERLAYState: MarshalJSON / UnmarshalJSON ---

func TestOVERLAYState_MarshalUnmarshalJSON(t *testing.T) {
	var s OVERLAYState
	if err := s.FromACTIVE(ACTIVE{}); err != nil {
		t.Fatalf("FromACTIVE error: %v", err)
	}
	b, err := json.Marshal(&s)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var s2 OVERLAYState
	if err := json.Unmarshal(b, &s2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	disc, err := s2.Discriminator()
	if err != nil {
		t.Fatalf("Discriminator error: %v", err)
	}
	if disc != "Active" {
		t.Errorf("expected discriminator 'Active', got %q", disc)
	}
}

// --- OVERLAYState: Merge variants ---

func TestOVERLAYState_MergeACTIVE(t *testing.T) {
	color := "green"
	var s OVERLAYState
	if err := s.FromACTIVE(ACTIVE{}); err != nil {
		t.Fatalf("FromACTIVE error: %v", err)
	}
	if err := s.MergeACTIVE(ACTIVE{Color: &color}); err != nil {
		t.Fatalf("MergeACTIVE error: %v", err)
	}
	got, err := s.AsACTIVE()
	if err != nil {
		t.Fatalf("AsACTIVE error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Active" {
		t.Errorf("expected Ui 'Active' after merge, got %q", got.Ui)
	}
}

func TestOVERLAYState_MergeINACTIVE(t *testing.T) {
	color := "gray"
	var s OVERLAYState
	if err := s.FromINACTIVE(INACTIVE{}); err != nil {
		t.Fatalf("FromINACTIVE error: %v", err)
	}
	if err := s.MergeINACTIVE(INACTIVE{Color: &color}); err != nil {
		t.Fatalf("MergeINACTIVE error: %v", err)
	}
	got, err := s.AsINACTIVE()
	if err != nil {
		t.Fatalf("AsINACTIVE error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Inactive" {
		t.Errorf("expected Ui 'Inactive' after merge, got %q", got.Ui)
	}
}

func TestOVERLAYState_MergeUNKNOWN(t *testing.T) {
	color := "white"
	var s OVERLAYState
	if err := s.FromUNKNOWN(UNKNOWN{}); err != nil {
		t.Fatalf("FromUNKNOWN error: %v", err)
	}
	if err := s.MergeUNKNOWN(UNKNOWN{Color: &color}); err != nil {
		t.Fatalf("MergeUNKNOWN error: %v", err)
	}
	got, err := s.AsUNKNOWN()
	if err != nil {
		t.Fatalf("AsUNKNOWN error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Unknown" {
		t.Errorf("expected Ui 'Unknown' after merge, got %q", got.Ui)
	}
}

// --- PODState: MarshalJSON / UnmarshalJSON ---

func TestPODState_MarshalUnmarshalJSON(t *testing.T) {
	var s PODState
	if err := s.FromFAILED(FAILED{}); err != nil {
		t.Fatalf("FromFAILED error: %v", err)
	}
	b, err := json.Marshal(&s)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var s2 PODState
	if err := json.Unmarshal(b, &s2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	disc, err := s2.Discriminator()
	if err != nil {
		t.Fatalf("Discriminator error: %v", err)
	}
	if disc != "Failed" {
		t.Errorf("expected discriminator 'Failed', got %q", disc)
	}
}

// --- PODState: Merge variants ---

func TestPODState_MergePENDING(t *testing.T) {
	color := "orange"
	var s PODState
	if err := s.FromPENDING(PENDING{}); err != nil {
		t.Fatalf("FromPENDING error: %v", err)
	}
	if err := s.MergePENDING(PENDING{Color: &color}); err != nil {
		t.Fatalf("MergePENDING error: %v", err)
	}
	got, err := s.AsPENDING()
	if err != nil {
		t.Fatalf("AsPENDING error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Pending" {
		t.Errorf("expected Ui 'Pending' after merge, got %q", got.Ui)
	}
}

func TestPODState_MergeSUCCEEDED(t *testing.T) {
	color := "green"
	var s PODState
	if err := s.FromSUCCEEDED(SUCCEEDED{}); err != nil {
		t.Fatalf("FromSUCCEEDED error: %v", err)
	}
	if err := s.MergeSUCCEEDED(SUCCEEDED{Color: &color}); err != nil {
		t.Fatalf("MergeSUCCEEDED error: %v", err)
	}
	got, err := s.AsSUCCEEDED()
	if err != nil {
		t.Fatalf("AsSUCCEEDED error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Succeeded" {
		t.Errorf("expected Ui 'Succeeded' after merge, got %q", got.Ui)
	}
}

func TestPODState_MergeFAILED(t *testing.T) {
	color := "red"
	var s PODState
	if err := s.FromFAILED(FAILED{}); err != nil {
		t.Fatalf("FromFAILED error: %v", err)
	}
	if err := s.MergeFAILED(FAILED{Color: &color}); err != nil {
		t.Fatalf("MergeFAILED error: %v", err)
	}
	got, err := s.AsFAILED()
	if err != nil {
		t.Fatalf("AsFAILED error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Failed" {
		t.Errorf("expected Ui 'Failed' after merge, got %q", got.Ui)
	}
}

func TestPODState_MergeUNKNOWN(t *testing.T) {
	color := "gray"
	var s PODState
	if err := s.FromUNKNOWN(UNKNOWN{}); err != nil {
		t.Fatalf("FromUNKNOWN error: %v", err)
	}
	if err := s.MergeUNKNOWN(UNKNOWN{Color: &color}); err != nil {
		t.Fatalf("MergeUNKNOWN error: %v", err)
	}
	got, err := s.AsUNKNOWN()
	if err != nil {
		t.Fatalf("AsUNKNOWN error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Unknown" {
		t.Errorf("expected Ui 'Unknown' after merge, got %q", got.Ui)
	}
}

// --- PROGRESS: PERCENTAGE ---

func TestPROGRESS_FromAndAsPERCENTAGE(t *testing.T) {
	var p PROGRESS
	if err := p.FromPERCENTAGE(0.75); err != nil {
		t.Fatalf("FromPERCENTAGE error: %v", err)
	}
	got, err := p.AsPERCENTAGE()
	if err != nil {
		t.Fatalf("AsPERCENTAGE error: %v", err)
	}
	if got != 0.75 {
		t.Errorf("expected 0.75, got %v", got)
	}
}

// TestPROGRESS_MergePERCENTAGE verifies that MergePERCENTAGE does not return an
// error. The underlying go-jsonmerge library does not replace primitive scalars,
// so the original value is preserved after a merge.
func TestPROGRESS_MergePERCENTAGE(t *testing.T) {
	var p PROGRESS
	if err := p.FromPERCENTAGE(0.1); err != nil {
		t.Fatalf("FromPERCENTAGE error: %v", err)
	}
	if err := p.MergePERCENTAGE(0.9); err != nil {
		t.Fatalf("MergePERCENTAGE error: %v", err)
	}
	// go-jsonmerge does not replace primitive scalars; original value is preserved.
	got, err := p.AsPERCENTAGE()
	if err != nil {
		t.Fatalf("AsPERCENTAGE error: %v", err)
	}
	if got != 0.1 {
		t.Errorf("expected original value 0.1 to be preserved after merge, got %v", got)
	}
}

// --- PROGRESS: MarshalJSON / UnmarshalJSON ---

func TestPROGRESS_MarshalUnmarshalJSON_Percentage(t *testing.T) {
	var p PROGRESS
	if err := p.FromPERCENTAGE(0.5); err != nil {
		t.Fatalf("FromPERCENTAGE error: %v", err)
	}
	b, err := json.Marshal(&p)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var p2 PROGRESS
	if err := json.Unmarshal(b, &p2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	got, err := p2.AsPERCENTAGE()
	if err != nil {
		t.Fatalf("AsPERCENTAGE error: %v", err)
	}
	if got != 0.5 {
		t.Errorf("expected 0.5, got %v", got)
	}
}

func TestPROGRESS_MarshalUnmarshalJSON_Steps(t *testing.T) {
	var p PROGRESS
	if err := p.FromSTEPS(STEPS{Finished: 7, Total: 10}); err != nil {
		t.Fatalf("FromSTEPS error: %v", err)
	}
	b, err := json.Marshal(&p)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var p2 PROGRESS
	if err := json.Unmarshal(b, &p2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	got, err := p2.AsSTEPS()
	if err != nil {
		t.Fatalf("AsSTEPS error: %v", err)
	}
	if got.Finished != 7 || got.Total != 10 {
		t.Errorf("expected {Finished:7, Total:10}, got %+v", got)
	}
}

// --- VECUState: MarshalJSON / UnmarshalJSON ---

func TestVECUState_MarshalUnmarshalJSON(t *testing.T) {
	var s VECUState
	if err := s.FromINPROGRESS(INPROGRESS{}); err != nil {
		t.Fatalf("FromINPROGRESS error: %v", err)
	}
	b, err := json.Marshal(&s)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	var s2 VECUState
	if err := json.Unmarshal(b, &s2); err != nil {
		t.Fatalf("UnmarshalJSON error: %v", err)
	}
	disc, err := s2.Discriminator()
	if err != nil {
		t.Fatalf("Discriminator error: %v", err)
	}
	if disc != "In Progress" {
		t.Errorf("expected discriminator 'In Progress', got %q", disc)
	}
}

// --- VECUState: Merge variants ---

func TestVECUState_MergeUNKNOWN(t *testing.T) {
	color := "gray"
	var s VECUState
	if err := s.FromUNKNOWN(UNKNOWN{}); err != nil {
		t.Fatalf("FromUNKNOWN error: %v", err)
	}
	if err := s.MergeUNKNOWN(UNKNOWN{Color: &color}); err != nil {
		t.Fatalf("MergeUNKNOWN error: %v", err)
	}
	got, err := s.AsUNKNOWN()
	if err != nil {
		t.Fatalf("AsUNKNOWN error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Unknown" {
		t.Errorf("expected Ui 'Unknown' after merge, got %q", got.Ui)
	}
}

func TestVECUState_MergeINPROGRESS(t *testing.T) {
	color := "blue"
	var s VECUState
	if err := s.FromINPROGRESS(INPROGRESS{}); err != nil {
		t.Fatalf("FromINPROGRESS error: %v", err)
	}
	if err := s.MergeINPROGRESS(INPROGRESS{Color: &color}); err != nil {
		t.Fatalf("MergeINPROGRESS error: %v", err)
	}
	got, err := s.AsINPROGRESS()
	if err != nil {
		t.Fatalf("AsINPROGRESS error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "In Progress" {
		t.Errorf("expected Ui 'In Progress' after merge, got %q", got.Ui)
	}
}

func TestVECUState_MergeACTIVE(t *testing.T) {
	color := "green"
	var s VECUState
	if err := s.FromACTIVE(ACTIVE{}); err != nil {
		t.Fatalf("FromACTIVE error: %v", err)
	}
	if err := s.MergeACTIVE(ACTIVE{Color: &color}); err != nil {
		t.Fatalf("MergeACTIVE error: %v", err)
	}
	got, err := s.AsACTIVE()
	if err != nil {
		t.Fatalf("AsACTIVE error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Active" {
		t.Errorf("expected Ui 'Active' after merge, got %q", got.Ui)
	}
}

func TestVECUState_MergeINACTIVE(t *testing.T) {
	color := "white"
	var s VECUState
	if err := s.FromINACTIVE(INACTIVE{}); err != nil {
		t.Fatalf("FromINACTIVE error: %v", err)
	}
	if err := s.MergeINACTIVE(INACTIVE{Color: &color}); err != nil {
		t.Fatalf("MergeINACTIVE error: %v", err)
	}
	got, err := s.AsINACTIVE()
	if err != nil {
		t.Fatalf("AsINACTIVE error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Inactive" {
		t.Errorf("expected Ui 'Inactive' after merge, got %q", got.Ui)
	}
}

func TestVECUState_MergeERROR(t *testing.T) {
	color := "red"
	var s VECUState
	if err := s.FromERROR(ERROR{}); err != nil {
		t.Fatalf("FromERROR error: %v", err)
	}
	if err := s.MergeERROR(ERROR{Color: &color}); err != nil {
		t.Fatalf("MergeERROR error: %v", err)
	}
	got, err := s.AsERROR()
	if err != nil {
		t.Fatalf("AsERROR error: %v", err)
	}
	if got.Color == nil || *got.Color != color {
		t.Errorf("expected Color %q after merge, got %v", color, got.Color)
	}
	if got.Ui != "Error" {
		t.Errorf("expected Ui 'Error' after merge, got %q", got.Ui)
	}
}
