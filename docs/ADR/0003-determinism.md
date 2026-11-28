# ADR-0003: Determinism is the contract

- Status: accepted
- Date: 2026-11-28
- Deciders: HalxDocs

## Context

The value of a simulation is not that it looks convincing once. It is that the same
inputs produce the same output every time. Without that, a failure can be described but
not reproduced, and a CI gate cannot tell a real regression from noise.

## Decision

- The engine advances in integer ticks. It never reads the wall clock.
- Randomness comes from a seeded PRNG owned by the run.
- Events get a monotonic sequence number and deterministic tie-breaking.
- JSON is emitted with a canonical field order and canonical number formatting.
- A run produces a trace hash. Replaying the same seed must reproduce that hash exactly.

## Consequences

### Positive

- Failures become reproducible artifacts.
- Regression checks in CI are cheap and reliable.

### Negative

- The engine loop must stay single-threaded for now.
- Every new event type has to be added to the canonical encoder and tested.

## Alternatives considered

- **Real-time simulation** — easier to watch, impossible to verify precisely.
- **Floating-point time** — convenient, but formatting differences break byte equality.
