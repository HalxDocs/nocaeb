package subsystems

import (
	"bytes"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/engine"
)

func TestEPSDrainsBattery(t *testing.T) {
	state := engine.State{"eps.battery": 85}
	ctx := &engine.StepContext{
		Tick:     1,
		State:    state,
		Recorder: engine.NewRecorder(&bytes.Buffer{}),
		Faults:   map[string]float64{},
	}

	eps := &EPS{}
	if err := eps.Step(ctx); err != nil {
		t.Fatalf("step: %v", err)
	}

	if got := state["eps.battery"]; got >= 85 {
		t.Fatalf("battery = %v, want less than 85", got)
	}
}
