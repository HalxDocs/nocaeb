package engine

import (
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// inject starts a fault and records it.
func (r *Run) inject(step *model.InjectStep) error {
	r.Faults.Start(step.Fault, step.Ticks, step.Magnitude)

	cause := r.Recorder.LastSeq()
	_, err := r.Recorder.Emit(r.Clock.Tick(), model.EventFault, &cause, map[string]any{
		"fault":     step.Fault,
		"ticks":     step.Ticks,
		"magnitude": step.Magnitude,
	})
	return err
}
