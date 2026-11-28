package engine

import (
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// send applies a command and records it.
func (r *Run) send(step *model.SendStep) error {
	if !ApplyCommand(step.Command, r.State) {
		return fmt.Errorf("send: unknown command %q", step.Command)
	}

	cause := r.Recorder.LastSeq()
	_, err := r.Recorder.Emit(r.Clock.Tick(), model.EventCommand, &cause, map[string]any{
		"command": step.Command,
	})
	return err
}
