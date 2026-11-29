package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/HalxDocs/nocaeb/internal/config"
	"github.com/HalxDocs/nocaeb/internal/engine"
	"github.com/HalxDocs/nocaeb/internal/subsystems"
)

func runCommand(args []string) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	dir := flags.String("mission", filepath.Join("examples", "cubesat-1u"), "mission directory")
	seed := flags.Int64("seed", 42, "PRNG seed")
	out := flags.String("out", filepath.Join("traces", "run.jsonl"), "trace output")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateSeed(*seed); err != nil {
		return err
	}

	satellite, err := config.LoadSatellite(filepath.Join(*dir, "satellite.yaml"))
	if err != nil {
		return err
	}
	if err := config.ValidateSatellite(satellite); err != nil {
		return err
	}

	procedure, err := config.LoadProcedure(filepath.Join(*dir, "procedure.yaml"))
	if err != nil {
		return err
	}
	if err := config.ValidateProcedure(procedure); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	file, err := os.Create(*out)
	if err != nil {
		return err
	}
	defer file.Close()

	run := engine.NewRun(satellite, procedure, file, *seed)
	run.Subsystems = subsystems.Default()
	if err := run.Execute(); err != nil {
		return err
	}

	fmt.Printf("trace written to %s\n", *out)
	return nil
}
