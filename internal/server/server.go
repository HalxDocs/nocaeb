package server

import (
	"net/http"

	"github.com/HalxDocs/nocaeb/internal/model"
	"github.com/HalxDocs/nocaeb/internal/ui"
)

// NewHandler builds the HTTP handler for a recorded trace.
func NewHandler(events []model.Event) (http.Handler, error) {
	assets, err := ui.FS()
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(assets)))
	mux.HandleFunc("/api/trace", makeHandleTrace(events))
	mux.HandleFunc("/api/explain", makeHandleExplain(events))

	return mux, nil
}
