package config

import (
	"path/filepath"
	"testing"
)

func TestExampleMissionLoads(t *testing.T) {
	dir := filepath.Join("..", "..", "examples", "cubesat-1u")

	satellite, err := LoadSatellite(filepath.Join(dir, "satellite.yaml"))
	if err != nil {
		t.Fatalf("load satellite: %v", err)
	}
	if err := ValidateSatellite(satellite); err != nil {
		t.Fatalf("validate satellite: %v", err)
	}

	procedure, err := LoadProcedure(filepath.Join(dir, "procedure.yaml"))
	if err != nil {
		t.Fatalf("load procedure: %v", err)
	}
	if err := ValidateProcedure(procedure); err != nil {
		t.Fatalf("validate procedure: %v", err)
	}

	invariants, err := LoadInvariants(filepath.Join(dir, "invariants.yaml"))
	if err != nil {
		t.Fatalf("load invariants: %v", err)
	}
	if err := ValidateInvariants(invariants); err != nil {
		t.Fatalf("validate invariants: %v", err)
	}
}
