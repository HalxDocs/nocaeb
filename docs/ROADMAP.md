# Build roadmap

Sections are built in order. Each step ends with tests and a commit.

## 0. Foundation — done

- README and non-goals
- ADR template and six decisions
- Planned structure and contribution rules
- Go module, Makefile, ignore rules
- Event envelope, virtual clock, seeded RNG, canonical encoder, CLI stub

## 1. Model and configuration — done

1. Satellite, procedure and invariant types
2. Strict YAML loaders, one file per type
3. Validation with readable errors
4. Example 1U mission files
5. Loader tests against the example

## 2. Engine — done

1. Event recorder with causal links
2. Subsystem interface
3. EPS, ADCS, COMM and OBC models
4. Fault registry and four fault models
5. Deterministic run loop
6. `nocaeb run` command

## 3. Verification — done

1. JSONL trace decoder (shared with replay)
2. Invariant checks over a trace
3. Determinism hash guard
4. `nocaeb verify --runs N` command

## 4. Replay — done

1. Causal explanation walker
2. `nocaeb replay` command

## 5. Embedded UI — done

1. TypeScript project setup
2. Telemetry timeline viewer
3. Causality panel
4. Go embed and `nocaeb serve`

## 6. Release — done

1. README with a worked example
2. Limits and non-goals documented honestly
3. Case study outline for halxdocs.com/work
