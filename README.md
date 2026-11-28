# nocaeb

`nocaeb` is "beacon" reversed. It is a local mission lab for small satellites: define a
spacecraft in YAML, run deterministic missions with injected failures, and verify the
behaviour with traces you can replay.

Status: pre-alpha. Nothing here is flight software.

## Quick start

```
go run ./cmd/nocaeb run      # write traces/run.jsonl
go run ./cmd/nocaeb verify   # check invariants and determinism
go run ./cmd/nocaeb serve    # open the replay UI on :8080
```

The example mission lives in `examples/cubesat-1u`. It deploys an antenna, survives a
comms blackout, enters nominal mode, then injects a brownout that deliberately breaches
the battery invariant. That failure is the point: `verify` should find it.

## Docs

- [Decisions](docs/DECISIONS.md)
- [Build roadmap](docs/ROADMAP.md)
- [Planned structure](docs/structure.md)
- [Limits and non-goals](docs/limits.md)
- [Case study outline](docs/case-study-outline.md)

## What this is not

A ground station, a flight framework, or a replacement for mission control software.
It is a tool for learning and verification on a laptop. Read the limits before trusting
any result.
