package verify

import (
	"path/filepath"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/config"
)

func TestVerifyExampleMission(t *testing.T) {
	dir := filepath.Join("..", "..", "examples", "cubesat-1u")
	satellite, err := config.LoadSatellite(filepath.Join(dir, "satellite.yaml"))
	if err != nil {
		t.Fatalf("load satellite: %v", err)
	}
	procedure, err := config.LoadProcedure(filepath.Join(dir, "procedure.yaml"))
	if err != nil {
		t.Fatalf("load procedure: %v", err)
	}
	invariants, err := config.LoadInvariants(filepath.Join(dir, "invariants.yaml"))
	if err != nil {
		t.Fatalf("load invariants: %v", err)
	}

	result, err := Verify(satellite, procedure, invariants, 3, 42)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !result.Deterministic {
		t.Fatal("example mission is not deterministic")
	}
	if len(result.Violations) < 3 {
		t.Fatalf("violations = %d, want at least one per seed", len(result.Violations))
	}
	for _, violation := range result.Violations {
		if violation.Seed == 0 {
			t.Fatal("violation is missing its seed")
		}
	}
}
