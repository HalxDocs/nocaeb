package subsystems

import (
	"github.com/HalxDocs/nocaeb/internal/engine"
	"github.com/HalxDocs/nocaeb/internal/model"
)

// OBC models the onboard computer watchdog and safe mode.
type OBC struct {
	alarmed bool
}

// Name identifies the subsystem.
func (o *OBC) Name() string {
	return "obc"
}

// Step applies one tick of watchdog counting.
func (o *OBC) Step(ctx *engine.StepContext) error {
	watchdog := ctx.State["obc.watchdog"] + 1
	ctx.State.Set("obc.watchdog", watchdog)

	if watchdog > 50 && !o.alarmed {
		o.alarmed = true
		cause := ctx.Recorder.LastSeq()
		if _, err := ctx.Recorder.Emit(ctx.Tick, model.EventAlarm, &cause, map[string]any{
			"source":  "obc",
			"level":   "critical",
			"message": "watchdog expired",
		}); err != nil {
			return err
		}
		ctx.State.Set("obc.mode", 0)
	}
	if watchdog <= 50 {
		o.alarmed = false
	}

	return nil
}
