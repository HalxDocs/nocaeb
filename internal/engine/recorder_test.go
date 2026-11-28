package engine

import (
	"bytes"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/model"
)

func TestRecorderSequencesEvents(t *testing.T) {
	var buf bytes.Buffer
	recorder := NewRecorder(&buf)

	first, err := recorder.Emit(0, model.EventTick, nil, map[string]any{})
	if err != nil {
		t.Fatalf("emit first: %v", err)
	}
	second, err := recorder.Emit(1, model.EventTick, &first, map[string]any{})
	if err != nil {
		t.Fatalf("emit second: %v", err)
	}

	if first != 1 || second != 2 {
		t.Fatalf("sequences = %d, %d; want 1, 2", first, second)
	}
	if recorder.LastSeq() != 2 {
		t.Fatalf("last seq = %d, want 2", recorder.LastSeq())
	}
}
