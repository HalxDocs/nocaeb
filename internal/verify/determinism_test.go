package verify

import (
	"testing"

	"github.com/HalxDocs/nocaeb/internal/model"
)

func TestTraceHashIsStable(t *testing.T) {
	events := []model.Event{{
		Seq:     1,
		Tick:    2,
		Type:    model.EventTelemetry,
		Payload: map[string]any{"values": map[string]any{"eps.battery": 85.0}},
	}}

	first, err := TraceHash(events)
	if err != nil {
		t.Fatalf("first hash: %v", err)
	}
	second, err := TraceHash(events)
	if err != nil {
		t.Fatalf("second hash: %v", err)
	}
	if first != second {
		t.Fatalf("hashes differ: %s != %s", first, second)
	}
}
