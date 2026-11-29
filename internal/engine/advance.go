package engine

import "github.com/HalxDocs/nocaeb/internal/model"

// emitTelemetry records all current channel values.
func (r *Run) emitTelemetry() error {
	values := make(map[string]any, len(r.State))
	for channel, value := range r.State {
		values[channel] = value
	}

	var cause *uint64
	if previous := r.Recorder.LastSeq(); previous > 0 {
		cause = &previous
	}

	_, err := r.Recorder.Emit(r.Clock.Tick(), model.EventTelemetry, cause, map[string]any{
		"values": values,
	})
	return err
}

// advance moves virtual time forward and steps every subsystem each tick.
func (r *Run) advance(ticks uint64) error {
	for range ticks {
		r.Clock.Advance()
		ctx := &StepContext{
			Tick:     r.Clock.Tick(),
			State:    r.State,
			RNG:      r.RNG,
			Recorder: r.Recorder,
			Faults:   r.Faults.Step(),
		}

		for _, subsystem := range r.Subsystems {
			if err := subsystem.Step(ctx); err != nil {
				return err
			}
		}

		if err := r.emitTelemetry(); err != nil {
			return err
		}
	}
	return nil
}
