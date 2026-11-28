package config

import (
	"fmt"
	"os"

	"github.com/HalxDocs/nocaeb/internal/model"
	"gopkg.in/yaml.v3"
)

// LoadSatellite reads and strictly parses a satellite definition.
func LoadSatellite(path string) (model.Satellite, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Satellite{}, fmt.Errorf("read satellite %s: %w", path, err)
	}

	var satellite model.Satellite
	if err := yaml.UnmarshalStrict(data, &satellite); err != nil {
		return model.Satellite{}, fmt.Errorf("parse satellite %s: %w", path, err)
	}

	return satellite, nil
}
