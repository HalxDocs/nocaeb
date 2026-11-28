package trace

import (
	"strings"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/model"
)

func TestExplain(t *testing.T) {
	cause := uint64(1)
	events := []model.Event{
		{Seq: 1, Tick: 1, Type: model.EventCommand},
		{Seq: 2, Tick: 2, Type: model.EventAlarm, Cause: &cause},
	}

	chain, err := Explain(events, 2)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if len(chain) != 2 {
		t.Fatalf("chain length = %d, want 2", len(chain))
	}
	formatted := FormatExplanation(chain)
	if !strings.Contains(formatted, "#1 tick=1 command") {
		t.Fatalf("unexpected format: %q", formatted)
	}
}
