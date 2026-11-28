package trace

import (
	"bytes"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/model"
)

func TestDecodeRoundTrip(t *testing.T) {
	event := model.Event{
		Seq:     1,
		Tick:    2,
		Type:    model.EventTelemetry,
		Payload: map[string]any{"values": map[string]any{"eps.battery": 85.0}},
	}
	encoded, err := Encode(event)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	events, err := Decode(bytes.NewReader(encoded))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	if events[0].Type != model.EventTelemetry {
		t.Fatalf("type = %q, want telemetry", events[0].Type)
	}
}
