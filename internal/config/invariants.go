package config

import (
	"fmt"
	"os"

	"github.com/HalxDocs/nocaeb/internal/model"
	"gopkg.in/yaml.v3"
)

// LoadInvariants reads and strictly parses invariant rules.
func LoadInvariants(path string) (model.Invariants, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Invariants{}, fmt.Errorf("read invariants %s: %w", path, err)
	}

	var invariants model.Invariants
	if err := yaml.UnmarshalStrict(data, &invariants); err != nil {
		return model.Invariants{}, fmt.Errorf("parse invariants %s: %w", path, err)
	}

	return invariants, nil
}
