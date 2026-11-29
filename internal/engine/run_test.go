package engine_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/config"
	"github.com/HalxDocs/nocaeb/internal/engine"
	"github.com/HalxDocs/nocaeb/internal/subsystems"
	"github.com/HalxDocs/nocaeb/internal/trace"
)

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

func TestTelemetryIsCausallyLinked(t *testing.T) {
	dir := filepath.Join("..", "..", "examples", "cubesat-1u")
	satellite, err := config.LoadSatellite(filepath.Join(dir, "satellite.yaml"))
	if err != nil {
		t.Fatalf("load satellite: %v", err)
	}
	procedure, err := config.LoadProcedure(filepath.Join(dir, "procedure.yaml"))
	if err != nil {
		t.Fatalf("load procedure: %v", err)
	}

	var buffer bytes.Buffer
	run := engine.NewRun(satellite, procedure, &buffer, 42)
	run.Subsystems = subsystems.Default()
	if err := run.Execute(); err != nil {
		t.Fatalf("execute mission: %v", err)
	}
	events, err := trace.Decode(&buffer)
	if err != nil {
		t.Fatalf("decode trace: %v", err)
	}
	if len(events) < 3 {
		t.Fatalf("events = %d, want at least 3", len(events))
	}
	if events[0].Cause != nil {
		t.Fatal("first event should have no cause")
	}
	if events[1].Cause == nil {
		t.Fatal("second event should link to the first")
	}
}
