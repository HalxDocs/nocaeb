package engine

import (
	"fmt"
	"io"

	"github.com/HalxDocs/nocaeb/internal/model"
	"github.com/HalxDocs/nocaeb/internal/trace"
)

// Recorder writes canonical events to an append-only stream.
type Recorder struct {
	writer io.Writer
	seq    uint64
}

// NewRecorder creates a recorder over a writer.
func NewRecorder(writer io.Writer) *Recorder {
	return &Recorder{writer: writer}
}

// Emit records one event and returns its sequence number.
func (r *Recorder) Emit(tick uint64, kind model.EventType, cause *uint64, payload map[string]any) (uint64, error) {
	r.seq++
	event := model.Event{
		Seq:     r.seq,
		Tick:    tick,
		Type:    kind,
		Cause:   cause,
		Payload: payload,
	}

	encoded, err := trace.Encode(event)
	if err != nil {
		return 0, fmt.Errorf("record event %d: %w", r.seq, err)
	}
	if _, err := r.writer.Write(encoded); err != nil {
		return 0, fmt.Errorf("write event %d: %w", r.seq, err)
	}

	return r.seq, nil
}

// LastSeq returns the most recent sequence number.
func (r *Recorder) LastSeq() uint64 {
	return r.seq
}
