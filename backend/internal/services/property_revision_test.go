package services

import (
	"encoding/json"
	"testing"

	"github.com/rera/property-platform/backend/internal/dto"
)

func TestRupeesUseIndianGrouping(t *testing.T) {
	for in, want := range map[float64]string{
		0: "", 950: "₹950", 25000: "₹25,000", 7500000: "₹75,00,000", 125000000: "₹12,50,00,000",
	} {
		if got := rupees(in); got != want {
			t.Errorf("rupees(%v) = %q, want %q", in, got, want)
		}
	}
}

// Saving one step must not undo another step's pending changes.
func TestMergePayloadKeepsEarlierSteps(t *testing.T) {
	desc, addr := "New description", "New address"
	first, err := mergePayload("", dto.UpdatePropertyRequest{Description: &desc})
	if err != nil {
		t.Fatal(err)
	}
	merged, err := mergePayload(first, dto.UpdatePropertyRequest{Address: &addr})
	if err != nil {
		t.Fatal(err)
	}
	var req dto.UpdatePropertyRequest
	if err := json.Unmarshal([]byte(merged), &req); err != nil {
		t.Fatal(err)
	}
	if req.Description == nil || *req.Description != desc || req.Address == nil || *req.Address != addr {
		t.Errorf("merged request lost a step: %s", merged)
	}
}

func TestDiffListsFieldsInFormOrder(t *testing.T) {
	before := map[string]string{"Title": "A", "Description": "x", "Unit 1": "2 BHK · ₹1", "Monthly rent": "₹10"}
	after := map[string]string{"Title": "A", "Description": "y", "Unit 1": "2 BHK · ₹2", "Unit 2": "3 BHK", "Monthly rent": "₹10"}
	got := diffSnapshots(before, after)
	var fields []string
	for _, c := range got {
		fields = append(fields, c.Field)
	}
	want := []string{"Description", "Unit 1", "Unit 2"}
	if len(fields) != len(want) {
		t.Fatalf("fields = %v, want %v", fields, want)
	}
	for i := range want {
		if fields[i] != want[i] {
			t.Fatalf("fields = %v, want %v", fields, want)
		}
	}
	if got[2].From != "" || got[2].To != "3 BHK" {
		t.Errorf("an added unit reads %+v", got[2])
	}
}
