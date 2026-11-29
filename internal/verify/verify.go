package verify

import (
	"bytes"
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/engine"
	"github.com/HalxDocs/nocaeb/internal/model"
	"github.com/HalxDocs/nocaeb/internal/subsystems"
	"github.com/HalxDocs/nocaeb/internal/trace"
)

// Result is the outcome of a verification batch.
type Result struct {
	Runs             int
	Hash             string
	Deterministic    bool
	Violations       []Violation
	FailedAssertions []AssertionFailure
}

// Failed reports whether verification found any problem.
func (r Result) Failed() bool {
	return !r.Deterministic || len(r.Violations) > 0 || len(r.FailedAssertions) > 0
}

// Verify runs the mission across seeds and checks the first trace.
func Verify(satellite model.Satellite, procedure model.Procedure, invariants model.Invariants, runs int, seed int64) (Result, error) {
	if runs < 1 {
		return Result{}, fmt.Errorf("runs must be at least 1")
	}

	result := Result{Runs: runs, Deterministic: true}
	var reference string

	for index := 0; index < runs; index++ {
		currentSeed := seed + int64(index)
		events, err := runOnce(satellite, procedure, currentSeed)
		if err != nil {
			return result, fmt.Errorf("seed %d: %w", currentSeed, err)
		}

		hash, err := TraceHash(events)
		if err != nil {
			return result, err
		}
		if index == 0 {
			reference = hash
			result.Hash = hash
		}

		violations := CheckInvariants(invariants, events)
		for i := range violations {
			violations[i].Seed = currentSeed
			result.Violations = append(result.Violations, violations[i])
		}

		failures := FailedAssertions(events)
		for i := range failures {
			failures[i].Seed = currentSeed
			result.FailedAssertions = append(result.FailedAssertions, failures[i])
		}
	}

	repeat, err := runOnce(satellite, procedure, seed)
	if err != nil {
		return result, fmt.Errorf("repeat seed %d: %w", seed, err)
	}
	repeatHash, err := TraceHash(repeat)
	if err != nil {
		return result, err
	}
	if !HashesMatch(reference, repeatHash) {
		result.Deterministic = false
	}

	return result, nil
}

// runOnce executes one run and returns its decoded events.
func runOnce(satellite model.Satellite, procedure model.Procedure, seed int64) ([]model.Event, error) {
	var buffer bytes.Buffer
	run := engine.NewRun(satellite, procedure, &buffer, seed)
	run.Subsystems = subsystems.Default()
	if err := run.Execute(); err != nil {
		return nil, err
	}
	return trace.Decode(&buffer)
}
