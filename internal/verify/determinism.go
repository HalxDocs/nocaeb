package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
	"github.com/HalxDocs/nocaeb/internal/trace"
)

// TraceHash returns a stable hash of the canonical encoding of a trace.
func TraceHash(events []model.Event) (string, error) {
	hash := sha256.New()
	for _, event := range events {
		encoded, err := trace.Encode(event)
		if err != nil {
			return "", fmt.Errorf("hash event %d: %w", event.Seq, err)
		}
		if _, err := hash.Write(encoded); err != nil {
			return "", fmt.Errorf("write event %d: %w", event.Seq, err)
		}
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// HashesMatch reports whether two trace hashes are identical.
func HashesMatch(reference, candidate string) bool {
	return reference == candidate
}
