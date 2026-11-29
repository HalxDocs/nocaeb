package subsystems

import (
	"testing"

	"github.com/HalxDocs/nocaeb/internal/engine"
)

func TestCOMMBlackout(t *testing.T) {
	state := engine.State{"comm.link": 1}
	ctx := &engine.StepContext{
		State:  state,
		Faults: map[string]float64{"comms_blackout": 1},
	}

	comm := &COMM{}
	if err := comm.Step(ctx); err != nil {
		t.Fatalf("step: %v", err)
	}

	if got := state["comm.link"]; got != 0 {
		t.Fatalf("link = %v, want 0 during blackout", got)
	}
}
