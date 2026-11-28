package trace

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// Encode writes one event as canonical JSON followed by a newline.
// Map keys are sorted by encoding/json, so repeated calls are byte-identical.
func Encode(event model.Event) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(event); err != nil {
		return nil, fmt.Errorf("encode event %d: %w", event.Seq, err)
	}

	return buf.Bytes(), nil
}
