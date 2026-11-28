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
	adcs.Step(ctx)

	if _, ok := state["adcs.attitude"]; !ok {
		t.Fatal("attitude was not written")
	}
}
