# ADR-0008: The web UI is a viewer

- Status: accepted
- Date: 2026-11-29
- Deciders: HalxDocs

## Context

The replay UI could let users edit procedures and rerun them. That is tempting, but the
determinism contract depends on authored files being the source of truth. A UI that
silently changes a procedure would make a trace impossible to reproduce from the repo.

## Decision

The UI can read a recorded trace, list events, show payloads, and walk causal chains.
It cannot author or edit configuration and cannot start a run. All changes go through
YAML files in Git.

## Consequences

### Positive

- Every trace maps to committed files and a seed.
- No hidden UI state can affect a result.

### Negative

- The UI is less convenient for quick experiments.
- New users must edit files rather than click.

## Alternatives considered

- **Editable UI with export** — possible, but exported files would need the same
  validation and versioning as hand-written ones, doubling the surface.
