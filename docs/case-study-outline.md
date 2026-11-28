# Case study outline

Working title: "Verifying a mission before the hardware exists."

Framing: this is not a ground system and not flight software. It is a tool built while
learning how spacecraft software is verified, and the limits are part of the story.

## Sections

1. **The problem** — mission verification is usually a control-room activity. There is
   no small laptop-sized way to learn the mechanics.
2. **Constraints** — deterministic runs, files you can diff, no cloud, no database,
   no pretence of physics fidelity.
3. **Architecture** — YAML config, virtual engine, subsystem models, fault scheduler,
   JSONL trace, verifier, embedded viewer. Link to ADRs.
4. **Decisions** — language split, determinism contract, config format, trace format,
   commit discipline. Each with its cost.
5. **What broke** — strict YAML decoder mistake, unused import, invariant that did not
   fail until the example was made honest. Keep these in.
6. **Where it landed** — CLI, verifier, replay, viewer. What it can and cannot do.
7. **Still open** — richer fault models, property-based scenarios, hardware adapters
   only if there is a real reason.

Publish when there is a working v1, not before.
