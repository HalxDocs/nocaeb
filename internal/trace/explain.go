package trace

import (
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// Explain walks the causal chain backwards from an event.
func Explain(events []model.Event, seq uint64) ([]model.Event, error) {
	bySeq := make(map[uint64]model.Event, len(events))
	for _, event := range events {
		bySeq[event.Seq] = event
	}

	current, ok := bySeq[seq]
	if !ok {
		return nil, fmt.Errorf("event %d not found", seq)
	}

	chain := []model.Event{current}
	for current.Cause != nil {
		parent, ok := bySeq[*current.Cause]
		if !ok {
			break
		}
		current = parent
		chain = append(chain, current)
	}

	return chain, nil
}
