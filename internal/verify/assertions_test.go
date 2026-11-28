package verify

import (
	"testing"

	"github.com/HalxDocs/nocaeb/internal/model"
)

func TestFailedAssertions(t *testing.T) {
	events := []model.Event{
		{Type: model.EventAssert, Payload: map[string]any{"ok": true}},
		{Seq: 4, Tick: 9, Type: model.EventAssert, Payload: map[string]any{"ok": false, "channel": "comm.link", "value": 0.0}},
	}

	failures := FailedAssertions(events)
	if len(failures) != 1 {
		t.Fatalf("failures = %d, want 1", len(failures))
	}
	if failures[0].Channel != "comm.link" {
		t.Fatalf("channel = %q, want comm.link", failures[0].Channel)
	}
}
