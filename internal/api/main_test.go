/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import "testing"

func TestCONTAINERState_FromAsDiscriminatorAndValue(t *testing.T) {
	tests := []struct {
		name       string
		from       func(*CONTAINERState) error
		as         func(CONTAINERState) (string, error)
		expectedUI string
		checkValue func(v interface{}) bool
	}{
		{
			name: "WAITING",
			from: func(s *CONTAINERState) error {
				return s.FromWAITING(WAITING{Ui: "bad", Color: stringPtr("blue"), Message: msgPtr("msg")})
			},
			as: func(s CONTAINERState) (string, error) {
				v, err := s.AsWAITING()
				return v.Ui, err
			},
			expectedUI: "Waiting",
			checkValue: func(v interface{}) bool {
				x, ok := v.(WAITING)
				return ok && x.Ui == "Waiting"
			},
		},
		{
			name: "RUNNING",
			from: func(s *CONTAINERState) error {
				return s.FromRUNNING(RUNNING{Ui: "bad", Color: stringPtr("blue"), Message: msgPtr("msg")})
			},
			as: func(s CONTAINERState) (string, error) {
				v, err := s.AsRUNNING()
				return v.Ui, err
			},
			expectedUI: "Running",
			checkValue: func(v interface{}) bool {
				x, ok := v.(RUNNING)
				return ok && x.Ui == "Running"
			},
		},
		{
			name: "TERMINATED",
			from: func(s *CONTAINERState) error {
				return s.FromTERMINATED(TERMINATED{Ui: "bad", Color: stringPtr("blue"), Message: msgPtr("msg")})
			},
			as: func(s CONTAINERState) (string, error) {
				v, err := s.AsTERMINATED()
				return v.Ui, err
			},
			expectedUI: "Terminated",
			checkValue: func(v interface{}) bool {
				x, ok := v.(TERMINATED)
				return ok && x.Ui == "Terminated"
			},
		},
		{
			name: "UNKNOWN",
			from: func(s *CONTAINERState) error {
				return s.FromUNKNOWN(UNKNOWN{Ui: "bad", Color: stringPtr("blue"), Message: msgPtr("msg")})
			},
			as: func(s CONTAINERState) (string, error) {
				v, err := s.AsUNKNOWN()
				return v.Ui, err
			},
			expectedUI: "Unknown",
			checkValue: func(v interface{}) bool {
				x, ok := v.(UNKNOWN)
				return ok && x.Ui == "Unknown"
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var s CONTAINERState
			if err := tc.from(&s); err != nil {
				t.Fatalf("from failed: %v", err)
			}

			ui, err := tc.as(s)
			if err != nil {
				t.Fatalf("as failed: %v", err)
			}
			if ui != tc.expectedUI {
				t.Fatalf("unexpected ui: got %q, want %q", ui, tc.expectedUI)
			}

			d, err := s.Discriminator()
			if err != nil {
				t.Fatalf("discriminator failed: %v", err)
			}
			if d != tc.expectedUI {
				t.Fatalf("unexpected discriminator: got %q, want %q", d, tc.expectedUI)
			}

			v, err := s.ValueByDiscriminator()
			if err != nil {
				t.Fatalf("value by discriminator failed: %v", err)
			}
			if !tc.checkValue(v) {
				t.Fatalf("unexpected value type/content for %s", tc.name)
			}
		})
	}
}

func TestCONTAINERState_MergeRUNNING_PreservesExistingFields(t *testing.T) {
	var s CONTAINERState
	if err := s.FromUNKNOWN(UNKNOWN{Color: stringPtr("blue"), Message: msgPtr("old")}); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := s.MergeRUNNING(RUNNING{}); err != nil {
		t.Fatalf("merge failed: %v", err)
	}

	v, err := s.AsRUNNING()
	if err != nil {
		t.Fatalf("as running failed: %v", err)
	}
	if v.Ui != "Running" {
		t.Fatalf("unexpected ui: %q", v.Ui)
	}
	if v.Color == nil || *v.Color != "blue" {
		t.Fatalf("expected preserved color blue")
	}
}

func TestCONTAINERState_ValueByDiscriminator_Unknown(t *testing.T) {
	var s CONTAINERState
	if err := s.UnmarshalJSON([]byte(`{"ui":"Nope"}`)); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	_, err := s.ValueByDiscriminator()
	if err == nil || err.Error() != "unknown discriminator value: Nope" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOVERLAYState_FromAsDiscriminatorAndValue(t *testing.T) {
	tests := []struct {
		name       string
		from       func(*OVERLAYState) error
		as         func(OVERLAYState) (string, error)
		expectedUI string
		checkValue func(v interface{}) bool
	}{
		{
			name: "ACTIVE",
			from: func(s *OVERLAYState) error { return s.FromACTIVE(ACTIVE{Ui: "bad"}) },
			as: func(s OVERLAYState) (string, error) {
				v, err := s.AsACTIVE()
				return v.Ui, err
			},
			expectedUI: "Active",
			checkValue: func(v interface{}) bool { x, ok := v.(ACTIVE); return ok && x.Ui == "Active" },
		},
		{
			name: "INACTIVE",
			from: func(s *OVERLAYState) error { return s.FromINACTIVE(INACTIVE{Ui: "bad"}) },
			as: func(s OVERLAYState) (string, error) {
				v, err := s.AsINACTIVE()
				return v.Ui, err
			},
			expectedUI: "Inactive",
			checkValue: func(v interface{}) bool { x, ok := v.(INACTIVE); return ok && x.Ui == "Inactive" },
		},
		{
			name: "UNKNOWN",
			from: func(s *OVERLAYState) error { return s.FromUNKNOWN(UNKNOWN{Ui: "bad"}) },
			as: func(s OVERLAYState) (string, error) {
				v, err := s.AsUNKNOWN()
				return v.Ui, err
			},
			expectedUI: "Unknown",
			checkValue: func(v interface{}) bool { x, ok := v.(UNKNOWN); return ok && x.Ui == "Unknown" },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var s OVERLAYState
			if err := tc.from(&s); err != nil {
				t.Fatalf("from failed: %v", err)
			}
			ui, err := tc.as(s)
			if err != nil {
				t.Fatalf("as failed: %v", err)
			}
			if ui != tc.expectedUI {
				t.Fatalf("unexpected ui: got %q, want %q", ui, tc.expectedUI)
			}
			d, err := s.Discriminator()
			if err != nil || d != tc.expectedUI {
				t.Fatalf("unexpected discriminator: %q, err=%v", d, err)
			}
			v, err := s.ValueByDiscriminator()
			if err != nil || !tc.checkValue(v) {
				t.Fatalf("unexpected value: %T err=%v", v, err)
			}
		})
	}
}

func TestOVERLAYState_ValueByDiscriminator_Unknown(t *testing.T) {
	var s OVERLAYState
	if err := s.UnmarshalJSON([]byte(`{"ui":"Nope"}`)); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	_, err := s.ValueByDiscriminator()
	if err == nil || err.Error() != "unknown discriminator value: Nope" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPODState_FromAsDiscriminatorAndValue(t *testing.T) {
	tests := []struct {
		name       string
		from       func(*PODState) error
		as         func(PODState) (string, error)
		expectedUI string
		checkValue func(v interface{}) bool
	}{
		{
			name: "PENDING",
			from: func(s *PODState) error { return s.FromPENDING(PENDING{Ui: "bad"}) },
			as: func(s PODState) (string, error) {
				v, err := s.AsPENDING()
				return v.Ui, err
			},
			expectedUI: "Pending",
			checkValue: func(v interface{}) bool { x, ok := v.(PENDING); return ok && x.Ui == "Pending" },
		},
		{
			name: "RUNNING",
			from: func(s *PODState) error { return s.FromRUNNING(RUNNING{Ui: "bad"}) },
			as: func(s PODState) (string, error) {
				v, err := s.AsRUNNING()
				return v.Ui, err
			},
			expectedUI: "Running",
			checkValue: func(v interface{}) bool { x, ok := v.(RUNNING); return ok && x.Ui == "Running" },
		},
		{
			name: "SUCCEEDED",
			from: func(s *PODState) error { return s.FromSUCCEEDED(SUCCEEDED{Ui: "bad"}) },
			as: func(s PODState) (string, error) {
				v, err := s.AsSUCCEEDED()
				return v.Ui, err
			},
			expectedUI: "Succeeded",
			checkValue: func(v interface{}) bool { x, ok := v.(SUCCEEDED); return ok && x.Ui == "Succeeded" },
		},
		{
			name: "FAILED",
			from: func(s *PODState) error { return s.FromFAILED(FAILED{Ui: "bad"}) },
			as: func(s PODState) (string, error) {
				v, err := s.AsFAILED()
				return v.Ui, err
			},
			expectedUI: "Failed",
			checkValue: func(v interface{}) bool { x, ok := v.(FAILED); return ok && x.Ui == "Failed" },
		},
		{
			name: "UNKNOWN",
			from: func(s *PODState) error { return s.FromUNKNOWN(UNKNOWN{Ui: "bad"}) },
			as: func(s PODState) (string, error) {
				v, err := s.AsUNKNOWN()
				return v.Ui, err
			},
			expectedUI: "Unknown",
			checkValue: func(v interface{}) bool { x, ok := v.(UNKNOWN); return ok && x.Ui == "Unknown" },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var s PODState
			if err := tc.from(&s); err != nil {
				t.Fatalf("from failed: %v", err)
			}
			ui, err := tc.as(s)
			if err != nil {
				t.Fatalf("as failed: %v", err)
			}
			if ui != tc.expectedUI {
				t.Fatalf("unexpected ui: got %q, want %q", ui, tc.expectedUI)
			}
			d, err := s.Discriminator()
			if err != nil || d != tc.expectedUI {
				t.Fatalf("unexpected discriminator: %q err=%v", d, err)
			}
			v, err := s.ValueByDiscriminator()
			if err != nil || !tc.checkValue(v) {
				t.Fatalf("unexpected value: %T err=%v", v, err)
			}
		})
	}
}

func TestPODState_ValueByDiscriminator_Unknown(t *testing.T) {
	var s PODState
	if err := s.UnmarshalJSON([]byte(`{"ui":"Nope"}`)); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	_, err := s.ValueByDiscriminator()
	if err == nil || err.Error() != "unknown discriminator value: Nope" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVECUState_FromAsDiscriminatorAndValue(t *testing.T) {
	tests := []struct {
		name       string
		from       func(*VECUState) error
		as         func(VECUState) (string, error)
		expectedUI string
		checkValue func(v interface{}) bool
	}{
		{
			name: "UNKNOWN",
			from: func(s *VECUState) error { return s.FromUNKNOWN(UNKNOWN{Ui: "bad"}) },
			as: func(s VECUState) (string, error) {
				v, err := s.AsUNKNOWN()
				return v.Ui, err
			},
			expectedUI: "Unknown",
			checkValue: func(v interface{}) bool { x, ok := v.(UNKNOWN); return ok && x.Ui == "Unknown" },
		},
		{
			name: "INPROGRESS",
			from: func(s *VECUState) error { return s.FromINPROGRESS(INPROGRESS{Ui: "bad"}) },
			as: func(s VECUState) (string, error) {
				v, err := s.AsINPROGRESS()
				return v.Ui, err
			},
			expectedUI: "In Progress",
			checkValue: func(v interface{}) bool { x, ok := v.(INPROGRESS); return ok && x.Ui == "In Progress" },
		},
		{
			name: "ACTIVE",
			from: func(s *VECUState) error { return s.FromACTIVE(ACTIVE{Ui: "bad"}) },
			as: func(s VECUState) (string, error) {
				v, err := s.AsACTIVE()
				return v.Ui, err
			},
			expectedUI: "Active",
			checkValue: func(v interface{}) bool { x, ok := v.(ACTIVE); return ok && x.Ui == "Active" },
		},
		{
			name: "INACTIVE",
			from: func(s *VECUState) error { return s.FromINACTIVE(INACTIVE{Ui: "bad"}) },
			as: func(s VECUState) (string, error) {
				v, err := s.AsINACTIVE()
				return v.Ui, err
			},
			expectedUI: "Inactive",
			checkValue: func(v interface{}) bool { x, ok := v.(INACTIVE); return ok && x.Ui == "Inactive" },
		},
		{
			name: "ERROR",
			from: func(s *VECUState) error { return s.FromERROR(ERROR{Ui: "bad"}) },
			as: func(s VECUState) (string, error) {
				v, err := s.AsERROR()
				return v.Ui, err
			},
			expectedUI: "Error",
			checkValue: func(v interface{}) bool { x, ok := v.(ERROR); return ok && x.Ui == "Error" },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var s VECUState
			if err := tc.from(&s); err != nil {
				t.Fatalf("from failed: %v", err)
			}
			ui, err := tc.as(s)
			if err != nil {
				t.Fatalf("as failed: %v", err)
			}
			if ui != tc.expectedUI {
				t.Fatalf("unexpected ui: got %q, want %q", ui, tc.expectedUI)
			}
			d, err := s.Discriminator()
			if err != nil || d != tc.expectedUI {
				t.Fatalf("unexpected discriminator: %q err=%v", d, err)
			}
			v, err := s.ValueByDiscriminator()
			if err != nil || !tc.checkValue(v) {
				t.Fatalf("unexpected value: %T err=%v", v, err)
			}
		})
	}
}

func TestVECUState_ValueByDiscriminator_Unknown(t *testing.T) {
	var s VECUState
	if err := s.UnmarshalJSON([]byte(`{"ui":"Nope"}`)); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	_, err := s.ValueByDiscriminator()
	if err == nil || err.Error() != "unknown discriminator value: Nope" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPROGRESS_StepsFromAsAndMerge(t *testing.T) {
	var p PROGRESS
	if err := p.FromSTEPS(STEPS{Finished: 1, Total: 10}); err != nil {
		t.Fatalf("from steps failed: %v", err)
	}

	s, err := p.AsSTEPS()
	if err != nil {
		t.Fatalf("as steps failed: %v", err)
	}
	if s.Finished != 1 || s.Total != 10 {
		t.Fatalf("unexpected steps: %+v", s)
	}

	if err := p.MergeSTEPS(STEPS{Finished: 3, Total: 10}); err != nil {
		t.Fatalf("merge steps failed: %v", err)
	}
	s2, err := p.AsSTEPS()
	if err != nil {
		t.Fatalf("as steps after merge failed: %v", err)
	}
	if s2.Finished != 3 || s2.Total != 10 {
		t.Fatalf("unexpected merged steps: %+v", s2)
	}
}
