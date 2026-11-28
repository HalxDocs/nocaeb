package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/HalxDocs/nocaeb/internal/trace"
)

func replayCommand(args []string) error {
	flags := flag.NewFlagSet("replay", flag.ContinueOnError)
	path := flags.String("trace", "traces/run.jsonl", "trace file")
	seq := flags.Uint64("explain", 0, "event sequence to explain")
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
	if len(events) == 0 {
		return fmt.Errorf("trace is empty")
	}

	if *seq > 0 {
		chain, err := trace.Explain(events, *seq)
		if err != nil {
			return err
		}
		fmt.Print(trace.FormatExplanation(chain))
		return nil
	}

	for _, event := range events {
		fmt.Printf("#%d tick=%d %s\n", event.Seq, event.Tick, event.Type)
	}
	return nil
}
