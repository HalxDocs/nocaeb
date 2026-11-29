package subsystems

import "github.com/HalxDocs/nocaeb/internal/engine"

// COMM models a simple binary communications link.
type COMM struct{}

// Name identifies the subsystem.
func (c *COMM) Name() string {
	return "comm"
}

// Step applies one tick of link state.
func (c *COMM) Step(ctx *engine.StepContext) error {
	link := 1.0
	if ctx.FaultActive("comms_blackout") {
		link = 0
	}
	ctx.State.Set("comm.link", link)
	return nil
}
