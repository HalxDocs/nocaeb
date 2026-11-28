# nocaeb

`nocaeb` is "beacon" reversed. It is a local mission lab for small satellites: define a
spacecraft in YAML, run deterministic missions with injected failures, and verify the
behaviour with traces you can replay.

Status: pre-alpha. Nothing here is flight software.

Start here:
- [Decisions](docs/DECISIONS.md)
- [Planned structure](docs/structure.md)
- [Language decision](docs/ADR/0002-languages.md)

What this is not: a ground station, a flight framework, or a replacement for mission
control software. It is a tool for learning and verification on a laptop.
