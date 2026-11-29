package subsystems

import (
	"github.com/HalxDocs/nocaeb/internal/engine"
	"github.com/HalxDocs/nocaeb/internal/model"
)

// EPS models the electrical power system with a simple battery balance.
type EPS struct {
	alarmed bool
}

// Name identifies the subsystem.
func (e *EPS) Name() string {
	return "eps"
}

// Step applies one tick of power draw and optional brownout.
func (e *EPS) Step(ctx *engine.StepContext) error {
	battery := ctx.State["eps.battery"] - 0.05
	if magnitude, ok := ctx.Faults["brownout"]; ok {
		battery -= magnitude
	}
	if battery < 0 {
		battery = 0
	}
	if battery > 100 {
		battery = 100
	}
	ctx.State.Set("eps.battery", battery)

	if battery < 20 && !e.alarmed {
		e.alarmed = true
		cause := ctx.Recorder.LastSeq()
		if _, err := ctx.Recorder.Emit(ctx.Tick, model.EventAlarm, &cause, map[string]any{
			"source":  "eps",
			"level":   "warn",
			"message": "battery below 20 percent",
		}); err != nil {
			return err
		}
	}
	if battery >= 25 {
		e.alarmed = false
	}

	return nil
}
