package subsystems

import "github.com/HalxDocs/nocaeb/internal/engine"

// ADCS models attitude with a seeded random walk.
type ADCS struct{}

// Name identifies the subsystem.
func (a *ADCS) Name() string {
	return "adcs"
}

// Step applies one tick of attitude change.
func (a *ADCS) Step(ctx *engine.StepContext) error {
	attitude := ctx.State["adcs.attitude"] + (ctx.RNG.Float64()-0.5)*0.5
	if magnitude, ok := ctx.Faults["sensor_drift"]; ok {
		attitude += magnitude * 0.1
	}
	if attitude > 180 {
		attitude -= 360
	}
	if attitude < -180 {
		attitude += 360
	}
	ctx.State.Set("adcs.attitude", attitude)
	return nil
}
