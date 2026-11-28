package config

import (
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// stepActions counts how many actions a step declares.
func stepActions(step model.Step) int {
	count := 0
	if step.Send != nil {
		count++
	}
	if step.Wait != nil {
		count++
	}
	if step.Assert != nil {
		count++
	}
	if step.Inject != nil {
		count++
	}
	if step.Expect != nil {
		count++
	}
	return count
}

// ValidateProcedure checks a procedure before the engine runs it.
func ValidateProcedure(procedure model.Procedure) error {
	if procedure.Version != 1 {
		return fmt.Errorf("procedure version = %d, want 1", procedure.Version)
	}
	if procedure.Name == "" {
		return fmt.Errorf("procedure name is required")
	}
	if len(procedure.Steps) == 0 {
		return fmt.Errorf("procedure %q has no steps", procedure.Name)
	}

	for index, step := range procedure.Steps {
		where := fmt.Sprintf("step %d", index+1)
		switch stepActions(step) {
		case 0:
			return fmt.Errorf("%s has no action", where)
		case 1:
		default:
			return fmt.Errorf("%s has more than one action", where)
		}

		switch {
		case step.Send != nil:
			if step.Send.Command == "" {
				return fmt.Errorf("%s send has no command", where)
			}
		case step.Wait != nil:
			if step.Wait.Ticks == 0 {
				return fmt.Errorf("%s wait has zero ticks", where)
			}
		case step.Assert != nil:
			if step.Assert.Channel == "" {
				return fmt.Errorf("%s assert has no channel", where)
			}
			if step.Assert.Equals == nil && step.Assert.Above == nil && step.Assert.Below == nil {
				return fmt.Errorf("%s assert has no condition", where)
			}
		case step.Inject != nil:
			if step.Inject.Fault == "" {
				return fmt.Errorf("%s inject has no fault", where)
			}
			if step.Inject.Ticks == 0 {
				return fmt.Errorf("%s inject has zero ticks", where)
			}
		case step.Expect != nil:
			if step.Expect.Channel == "" {
				return fmt.Errorf("%s expect has no channel", where)
			}
			if step.Expect.Equals == nil && step.Expect.Above == nil && step.Expect.Below == nil {
				return fmt.Errorf("%s expect has no condition", where)
			}
			if step.Expect.Within == 0 {
				return fmt.Errorf("%s expect has zero window", where)
			}
		}
	}

	return nil
}
