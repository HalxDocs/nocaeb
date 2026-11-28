package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HalxDocs/nocaeb/internal/model"
)

func TestHandlers(t *testing.T) {
	events := []model.Event{{Seq: 1, Tick: 1, Type: model.EventCommand}}
	handler, err := NewHandler(events)
	if err != nil {
		t.Fatalf("new handler: %v", err)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/trace", nil))
	var decoded []model.Event
	if err := json.Unmarshal(response.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("decode trace: %v", err)
	}
	if len(decoded) != 1 {
		t.Fatalf("events = %d, want 1", len(decoded))
	}
}
