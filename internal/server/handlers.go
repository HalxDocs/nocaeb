package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/HalxDocs/nocaeb/internal/model"
	"github.com/HalxDocs/nocaeb/internal/trace"
)

func writeJSON(writer http.ResponseWriter, value any) {
	writer.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(writer).Encode(value)
}

func makeHandleTrace(events []model.Event) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, events)
	}
}

func makeHandleExplain(events []model.Event) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		raw := request.URL.Query().Get("seq")
		seq, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || seq == 0 {
			http.Error(writer, "seq must be a positive integer", http.StatusBadRequest)
			return
		}

		chain, err := trace.Explain(events, seq)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(writer, chain)
	}
}
