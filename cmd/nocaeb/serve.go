package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/HalxDocs/nocaeb/internal/server"
	"github.com/HalxDocs/nocaeb/internal/trace"
)

func serveCommand(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	path := flags.String("trace", "traces/run.jsonl", "trace file")
	addr := flags.String("addr", "127.0.0.1:8080", "listen address")
	if err := flags.Parse(args); err != nil {
		return err
	}

	file, err := os.Open(*path)
	if err != nil {
		return err
	}
	defer file.Close()

	events, err := trace.Decode(file)
	if err != nil {
		return err
	}

	handler, err := server.NewHandler(events)
	if err != nil {
		return err
	}

	fmt.Printf("nocaeb serving http://%s\n", *addr)
	return http.ListenAndServe(*addr, handler)
}
