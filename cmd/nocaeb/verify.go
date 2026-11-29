package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/HalxDocs/nocaeb/internal/config"
	"github.com/HalxDocs/nocaeb/internal/verify"
)

func verifyCommand(args []string) error {
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	dir := flags.String("mission", filepath.Join("examples", "cubesat-1u"), "mission directory")
	runs := flags.Int("runs", 10, "number of seeds to run")
	seed := flags.Int64("seed", 42, "first PRNG seed")
	allowFail := flags.Bool("allow-fail", false, "print result without failing")
	asJSON := flags.Bool("json", false, "print machine-readable result")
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

	invariants, err := config.LoadInvariants(filepath.Join(*dir, "invariants.yaml"))
	if err != nil {
		return err
	}
	if err := config.ValidateInvariants(invariants); err != nil {
		return err
	}

	result, err := verify.Verify(satellite, procedure, invariants, *runs, *seed)
	if err != nil {
		return err
	}

	if *asJSON {
		output := verifyJSON{
			Runs:             result.Runs,
			Deterministic:    result.Deterministic,
			Hash:             result.Hash,
			Violations:       len(result.Violations),
			FailedAssertions: len(result.FailedAssertions),
			Failed:           result.Failed(),
		}
		if err := json.NewEncoder(os.Stdout).Encode(output); err != nil {
			return err
		}
	} else {
		fmt.Printf("runs: %d\n", result.Runs)
		fmt.Printf("deterministic: %t\n", result.Deterministic)
		fmt.Printf("trace hash: %s\n", result.Hash)
		fmt.Printf("invariant violations: %d\n", len(result.Violations))
		fmt.Printf("failed assertions: %d\n", len(result.FailedAssertions))
	}

	if result.Failed() && !*allowFail {
		return fmt.Errorf("verification failed")
	}
	return nil
}

type verifyJSON struct {
	Runs             int    `json:"runs"`
	Deterministic    bool   `json:"deterministic"`
	Hash             string `json:"hash"`
	Violations       int    `json:"violations"`
	FailedAssertions int    `json:"failed_assertions"`
	Failed           bool   `json:"failed"`
}
