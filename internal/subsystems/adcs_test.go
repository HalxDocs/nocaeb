package subsystems

import (
	"testing"

	"github.com/HalxDocs/nocaeb/internal/engine"
)

func TestADCSStep(t *testing.T) {
	state := engine.State{"adcs.attitude": 0}
	ctx := &engine.StepContext{
		State:  state,
		RNG:    engine.NewRNG(1),
		Faults: map[string]float64{},
	}

	adcs := &ADCS{}
	if err := adcs.Step(ctx); err != nil {
		t.Fatalf("step: %v", err)
	}

	if _, ok := state["adcs.attitude"]; !ok {
		t.Fatal("attitude was not written")
	}
}
