package verify

import (
	"github.com/HalxDocs/nocaeb/internal/model"
)

// Violation is one invariant breach found in a trace.
type Violation struct {
	Rule    string
	Channel string
	Tick    uint64
	Value   float64
	Bound   string
	Seed    int64
}

// CheckInvariants scans telemetry events for rule breaches.
func CheckInvariants(invariants model.Invariants, events []model.Event) []Violation {
	violations := make([]Violation, 0)

	for _, event := range events {
		if event.Type != model.EventTelemetry {
			continue
		}
		values, ok := event.Payload["values"].(map[string]any)
		if !ok {
			continue
		}

		for _, rule := range invariants.Rules {
			raw, ok := values[rule.Channel]
			if !ok {
				continue
			}
			value, ok := raw.(float64)
			if !ok {
				continue
			}

			if rule.Min != nil && value < *rule.Min {
				violations = append(violations, Violation{Rule: rule.Name, Channel: rule.Channel, Tick: event.Tick, Value: value, Bound: "min"})
			}
			if rule.Max != nil && value > *rule.Max {
				violations = append(violations, Violation{Rule: rule.Name, Channel: rule.Channel, Tick: event.Tick, Value: value, Bound: "max"})
			}
		}
	}

	return violations
}
