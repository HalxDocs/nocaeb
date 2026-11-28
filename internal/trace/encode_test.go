package trace

import (
	"bytes"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/model"
)

func TestEncodeIsStable(t *testing.T) {
	cause := uint64(2)
	event := model.Event{
		Seq:     3,
		Tick:    10,
		Type:    model.EventAlarm,
		Cause:   &cause,
		Payload: map[string]any{"level": "warn", "value": 3.5},
	}

	first, err := Encode(event)
	if err != nil {
		t.Fatalf("first encode: %v", err)
	}
	second, err := Encode(event)
	if err != nil {
		t.Fatalf("second encode: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("encoding is not stable:\n%s\n%s", first, second)
	}

	want := "{\"seq\":3,\"tick\":10,\"type\":\"alarm\",\"cause\":2,\"payload\":{\"level\":\"warn\",\"value\":3.5}}\n"
	if string(first) != want {
		t.Fatalf("encoded event = %q, want %q", first, want)
	}
}
