# Contributing

This repo is built in small, explained commits.

- One logical change per commit.
- If the change decides architecture, write an ADR in `docs/ADR/` first.
- Update `docs/DECISIONS.md` when a new ADR is added.
- Commit messages explain why the change exists.
- Run `go test ./...` before committing Go code.
- Keep `internal/engine` free of CLI and UI concerns.
