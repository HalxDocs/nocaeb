package engine

import (
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// assert checks a channel at the current tick and records the result.
func (r *Run) assert(step *model.AssertStep) error {
	value, ok := r.State.Value(step.Channel)
	if !ok {
		return fmt.Errorf("assert: unknown channel %q", step.Channel)
	}

	matched := conditionMet(value, step.Equals, step.Above, step.Below)
	cause := r.Recorder.LastSeq()
	if _, err := r.Recorder.Emit(r.Clock.Tick(), model.EventAssert, &cause, map[string]any{
		"channel": step.Channel,
		"value":   value,
		"ok":      matched,
	}); err != nil {
		return err
	}

	if !matched {
		return fmt.Errorf("assert: channel %q has value %v, condition not met", step.Channel, value)
	}
	return nil
}
