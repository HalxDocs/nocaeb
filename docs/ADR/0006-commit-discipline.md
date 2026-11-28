# ADR-0006: Atomic commits and recorded decisions

- Status: accepted
- Date: 2026-11-28
- Deciders: HalxDocs

## Context

This project is meant to be built slowly and read later. A large commit that adds a
subsystem, a config format, and three fixes at once hides why each piece exists. A long
history of small, explained changes is more useful than a short tidy one.

## Decision

- One logical change per commit: a file, a function, a test, or a documented decision.
- Commit messages say what changed and why, not just what.
- Architectural choices get an ADR before or with the code that implements them.
- Small implementation choices live in the commit message.
- No "wip" as a permanent message. No squashing decisions away.
- The goal is many honest commits, not an arbitrary commit count.

## Consequences

### Positive

- Any line can be traced back to a decision or a reason.
- Bad choices can be reverted without taking half the project with them.

### Negative

- The history is long and noisy by design.
- Rebasing needs care so that individual decisions stay intact.
