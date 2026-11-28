package engine

import (
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// executeStep dispatches one procedure step.
func (r *Run) executeStep(index int, step model.Step) error {
	switch {
	case step.Send != nil:
		return r.send(step.Send)
	case step.Wait != nil:
		return r.advance(step.Wait.Ticks)
	case step.Assert != nil:
		return r.assert(step.Assert)
	case step.Inject != nil:
		return r.inject(step.Inject)
	case step.Expect != nil:
		return r.expect(step.Expect)
	default:
		return fmt.Errorf("step %d has no action", index+1)
	}
}
