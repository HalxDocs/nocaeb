# Changelog

## 0.1.0 — unreleased

### Added

- ADRs for naming, languages, determinism, config, traces, commits, faults and the
  read-only UI.
- YAML configuration for satellites, procedures and invariants, with strict parsing
  and validation.
- Deterministic engine with virtual clock, seeded RNG, four subsystem models and four
  injectable faults.
- JSONL traces with causal links and a canonical hash guard.
- Batch verification across seeds, invariant checks and assertion collection.
- Replay CLI and embedded TypeScript viewer with causal explanations.
- CI workflow, MIT license and build roadmap.
- Machine-readable `--json` verification output and seed validation.
- Payload view, causal-chain reasons and keyboard navigation in the replay UI.

### Fixed

- Invariants are now checked on every verified seed, not just the first.
- Subsystem record errors are propagated instead of ignored.
- Telemetry events carry a causal link to the previous event.
- Verification now checks every seed and reports which seed failed.
