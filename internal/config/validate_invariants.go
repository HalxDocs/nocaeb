package config

import (
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// ValidateInvariants checks invariant rules before verification uses them.
func ValidateInvariants(invariants model.Invariants) error {
	if invariants.Version != 1 {
		return fmt.Errorf("invariants version = %d, want 1", invariants.Version)
	}
	if len(invariants.Rules) == 0 {
		return fmt.Errorf("invariants have no rules")
	}

	for index, rule := range invariants.Rules {
		where := fmt.Sprintf("rule %d", index+1)
		if rule.Name == "" {
			return fmt.Errorf("%s has no name", where)
		}
		if rule.Channel == "" {
			return fmt.Errorf("%s has no channel", where)
		}
		if rule.Min == nil && rule.Max == nil {
			return fmt.Errorf("%s has no bound", where)
		}
		if rule.Min != nil && rule.Max != nil && *rule.Min > *rule.Max {
			return fmt.Errorf("%s has min greater than max", where)
		}
	}

	return nil
}
