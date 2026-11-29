package subsystems

import (
	"bytes"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/engine"
)

func TestOBCWatchdog(t *testing.T) {
	state := engine.State{"obc.watchdog": 50, "obc.mode": 1}
	ctx := &engine.StepContext{
		Tick:     1,
		State:    state,
		Recorder: engine.NewRecorder(&bytes.Buffer{}),
		Faults:   map[string]float64{},
	}

	obc := &OBC{}
	if err := obc.Step(ctx); err != nil {
		t.Fatalf("step: %v", err)
	}

	if got := state["obc.mode"]; got != 0 {
		t.Fatalf("mode = %v, want 0 after watchdog expiry", got)
	}
}
