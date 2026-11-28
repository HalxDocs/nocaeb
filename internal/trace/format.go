package trace

import (
	"fmt"
	"strings"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// FormatExplanation renders a causal chain in chronological order.
func FormatExplanation(chain []model.Event) string {
	var builder strings.Builder
	for index := len(chain) - 1; index >= 0; index-- {
		event := chain[index]
		fmt.Fprintf(&builder, "#%d tick=%d %s\n", event.Seq, event.Tick, event.Type)
	}
	return builder.String()
}
