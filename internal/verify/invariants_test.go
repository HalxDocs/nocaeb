package verify

import (
	"testing"

	"github.com/HalxDocs/nocaeb/internal/model"
)

func TestCheckInvariants(t *testing.T) {
	min := 20.0
	invariants := model.Invariants{
		Rules: []model.Rule{{Name: "battery-safe", Channel: "eps.battery", Min: &min}},
	}
	events := []model.Event{{
		Tick:    7,
		Type:    model.EventTelemetry,
		Payload: map[string]any{"values": map[string]any{"eps.battery": 12.0}},
	}}

	violations := CheckInvariants(invariants, events)
	if len(violations) != 1 {
		t.Fatalf("violations = %d, want 1", len(violations))
	}
	if violations[0].Bound != "min" {
		t.Fatalf("bound = %q, want min", violations[0].Bound)
	}
}
