# Planned structure

```
cmd/nocaeb/          CLI entry point
internal/
  engine/            virtual clock, scheduler, event recorder
  model/             satellite, telemetry, command types
  subsystems/        eps, adcs, comm, obc models
  faults/            brownout, drift, blackout, watchdog
  verify/            assertions, invariants, batch runs
  trace/             canonical encoding, hashing, replay
ui/                  TypeScript source for the embedded web UI
examples/            example missions and procedures
docs/ADR/            architecture decision records
```

Rules:

- `internal/engine` does not import UI, CLI, or file-loading code.
- Subsystem models import `model` only.
- All file formats are documented in `docs/` before code depends on them.
- The CLI is a thin adapter over `internal/`.
