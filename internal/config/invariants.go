package config

import (
	"bytes"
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

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	var invariants model.Invariants
	if err := decoder.Decode(&invariants); err != nil {
		return model.Invariants{}, fmt.Errorf("parse invariants %s: %w", path, err)
	}

	return invariants, nil
}
