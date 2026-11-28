# ADR-0002: Languages and file formats

- Status: accepted
- Date: 2026-11-28
- Deciders: HalxDocs

## Context

nocaeb needs a deterministic simulation core, a CLI, a small local UI, and artifacts that
can be committed to Git. The deliverable should be close to a single binary. The author
already writes Go and TypeScript and wants to keep the dependency surface small.

## Decision

- **Go** for the engine, CLI, and HTTP server. Virtual time and an explicit event loop
  are easier to control when there is no hidden runtime scheduler in the core.
- **TypeScript** (strict, no UI framework) for the embedded web UI, compiled to static
  assets and served through `go:embed`.
- **YAML** for authored configuration: satellite, procedure, invariants.
- **JSONL** for run traces: append-only, diffable, one event per line.
- **Markdown** for all documentation and decisions.

## Consequences

### Positive

- One binary to distribute; UI assets are compiled in.
- No database, no accounts, no hosted service.
- Config and traces both work in Git and in code review.

### Negative

- Two toolchains for a small project.
- The UI has to stay intentionally simple to avoid pulling in a framework.

## Alternatives considered

- **Rust** — good fit technically, slower to iterate for this scope and less familiar.
- **Python** — fast to prototype, but a runtime dependency and harder to make a clean
  single-binary deliverable.
- **React SPA** — unnecessary weight for a read-only telemetry viewer.
- **Plain JavaScript** — no type checking; TypeScript costs little and catches drift.
