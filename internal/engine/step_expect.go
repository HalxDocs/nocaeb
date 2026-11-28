package engine

import (
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// expect waits up to a window for a channel to satisfy a condition.
func (r *Run) expect(step *model.ExpectStep) error {
	for waited := uint64(0); waited <= step.Within; waited++ {
		value, ok := r.State.Value(step.Channel)
		if !ok {
			return fmt.Errorf("expect: unknown channel %q", step.Channel)
		}
		if conditionMet(value, step.Equals, step.Above, step.Below) {
			return r.recordExpect(step.Channel, value, true)
		}
		if waited < step.Within {
			if err := r.advance(1); err != nil {
				return err
			}
		}
	}

	value, _ := r.State.Value(step.Channel)
	if err := r.recordExpect(step.Channel, value, false); err != nil {
		return err
	}
	return fmt.Errorf("expect: channel %q did not reach condition within %d ticks", step.Channel, step.Within)
}

// recordExpect writes one assert event for an expect step.
func (r *Run) recordExpect(channel string, value float64, ok bool) error {
	cause := r.Recorder.LastSeq()
	_, err := r.Recorder.Emit(r.Clock.Tick(), model.EventAssert, &cause, map[string]any{
		"channel": channel,
		"value":   value,
		"ok":      ok,
	})
	return err
}
