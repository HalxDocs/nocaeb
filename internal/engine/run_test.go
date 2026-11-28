package engine_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/config"
	"github.com/HalxDocs/nocaeb/internal/engine"
	"github.com/HalxDocs/nocaeb/internal/subsystems"
)

func loadMission(t *testing.T) (config struct {
	Satellite interface{}
}) {
	t.Helper()
	return struct {
		Satellite interface{}
	}{}
}

func TestExampleMissionIsDeterministic(t *testing.T) {
	dir := filepath.Join("..", "..", "examples", "cubesat-1u")

	satellite, err := config.LoadSatellite(filepath.Join(dir, "satellite.yaml"))
	if err != nil {
		t.Fatalf("load satellite: %v", err)
	}
	procedure, err := config.LoadProcedure(filepath.Join(dir, "procedure.yaml"))
	if err != nil {
		t.Fatalf("load procedure: %v", err)
	}

	var first, second bytes.Buffer
	for _, buffer := range []*bytes.Buffer{&first, &second} {
		run := engine.NewRun(satellite, procedure, buffer, 42)
		run.Subsystems = subsystems.Default()
		if err := run.Execute(); err != nil {
			t.Fatalf("execute mission: %v", err)
		}
	}

	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("same seed produced different traces")
	}
}
