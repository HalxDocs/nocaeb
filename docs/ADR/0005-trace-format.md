# ADR-0005: JSONL traces with causal ordering

- Status: accepted
- Date: 2026-11-28
- Deciders: HalxDocs

## Context

A run needs to answer two questions after the fact: what happened, and why did it happen?
A human-readable summary cannot do the second one honestly. The raw record has to keep
causal links between events.

## Decision

Each run writes one append-only JSONL file. Every line has an envelope:

```
{ "seq": 17, "tick": 420, "type": "alarm", "cause": 15, "payload": { ... } }
```

- `seq` is monotonic.
- `tick` is virtual time.
- `cause` points to an earlier `seq`, or is null.
- `payload` is typed per event kind.
- Field order and formatting are canonical so traces can be hashed.

## Consequences

### Positive

- Replay can walk causality backwards.
- Traces can be tailed, grepped, and diffed with standard tools.

### Negative

- Every event kind needs a documented payload shape.
- Large runs produce large files; v1 accepts that trade-off.

## Alternatives considered

- **SQLite** — queryable, but not diffable and adds a dependency.
- **Plain text log** — readable, but causality and parsing become fragile.
