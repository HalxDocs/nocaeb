package engine

import (
	"fmt"
	"io"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// Run executes one procedure against one satellite.
type Run struct {
	Satellite  model.Satellite
	Procedure  model.Procedure
	Subsystems []Subsystem
	Recorder   *Recorder
	RNG        *RNG
	Clock      *Clock
	Faults     *FaultScheduler
	State      State
}

// NewRun prepares a run writing its trace to writer.
func NewRun(satellite model.Satellite, procedure model.Procedure, writer io.Writer, seed int64) *Run {
	return &Run{
		Satellite: satellite,
		Procedure: procedure,
		Recorder:  NewRecorder(writer),
		RNG:       NewRNG(seed),
		Clock:     NewClock(),
		Faults:    NewFaultScheduler(),
		State:     NewState(satellite),
	}
}

// Execute runs every step and writes the final event.
func (r *Run) Execute() error {
	if err := r.emitTelemetry(); err != nil {
		return fmt.Errorf("initial telemetry: %w", err)
	}

	for index, step := range r.Procedure.Steps {
		if err := r.executeStep(index, step); err != nil {
			return fmt.Errorf("step %d: %w", index+1, err)
		}
	}

	cause := r.Recorder.LastSeq()
	_, err := r.Recorder.Emit(r.Clock.Tick(), model.EventRunEnd, &cause, map[string]any{
		"status": "ok",
	})
	return err
}
