package config

import (
	"bytes"
	"fmt"
	"os"

	"github.com/HalxDocs/nocaeb/internal/model"
	"gopkg.in/yaml.v3"
)

// LoadProcedure reads and strictly parses a procedure.
func LoadProcedure(path string) (model.Procedure, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Procedure{}, fmt.Errorf("read procedure %s: %w", path, err)
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	var procedure model.Procedure
	if err := decoder.Decode(&procedure); err != nil {
		return model.Procedure{}, fmt.Errorf("parse procedure %s: %w", path, err)
	}

	return procedure, nil
}
