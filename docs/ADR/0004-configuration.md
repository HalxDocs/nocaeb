# ADR-0004: YAML for authored configuration

- Status: accepted
- Date: 2026-11-28
- Deciders: HalxDocs

## Context

Mission definitions, procedures, and invariants will be written by hand, read in review,
and kept next to code. They need to be easy to edit and easy to diff. A bespoke language
would need a parser, a formatter, and documentation before the engine is useful.

## Decision

Use three YAML file kinds, each with a `version: 1` field:

- `satellite.yaml` — subsystems, telemetry channels, commands, initial state.
- `procedure.yaml` — ordered steps: send, wait, assert, inject, expect.
- `invariants.yaml` — conditions that must hold across a run.

No custom DSL in v1. Step types are fixed and validated against a schema.

## Consequences

### Positive

- Reviewable in a normal pull request.
- No parser to maintain beyond a YAML library.
- Version field allows format changes later.

### Negative

- YAML is verbose for long procedures.
- Validation errors need careful messages, or users get confusing failures.

## Alternatives considered

- **Custom DSL** — nicer syntax, too much upfront work.
- **JSON** — valid but unpleasant to hand-edit.
- **TOML** — less familiar for this kind of nested config.
