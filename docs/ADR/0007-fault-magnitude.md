# ADR-0007: Faults are a name-to-magnitude map

- Status: accepted
- Date: 2026-11-29
- Deciders: HalxDocs

## Context

Faults need to affect subsystem models without giving each fault a bespoke interface.
A brownout drains battery, sensor drift shifts attitude, and a comms blackout forces
the link to zero. Each has a duration and a strength.

## Decision

`FaultScheduler` keeps a map of active fault name to magnitude. A fault is active when
its name is present in the map, even if the magnitude is zero. The scheduler decrements
remaining ticks on each engine tick and removes the entry when it reaches zero.
Subsystems read the magnitude with `FaultMagnitude(name)` and check presence with
`FaultActive(name)`.

## Consequences

### Positive

- Adding a fault needs no change to the subsystem interface.
- Presence and strength are explicit and testable.

### Negative

- Magnitude meaning is per-fault and must be documented in `docs/config.md`.
- Two faults with the same name replace each other rather than stacking.

## Alternatives considered

- **Typed fault structs** — clearer per fault, but adds an interface each subsystem
  must understand.
- **Boolean faults only** — simpler, but cannot express strength.
