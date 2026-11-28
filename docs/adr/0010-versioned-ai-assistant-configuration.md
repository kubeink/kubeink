# 0010. Versioned configuration for AI coding assistants

- **Status:** Accepted
- **Date:** 2026-11-28

## Context

Contributors increasingly work with AI coding assistants. Without shared
instructions, each assistant guesses the project's commands, conventions and
limits, and may run commands or touch files it should not.

## Decision

The repository versions the configuration for AI coding assistants: an
`AGENTS.md` at the root and in each component, a `CLAUDE.md` that imports it,
and a `.claude/settings.json` with the permissions and hooks every contributor
shares. This configuration is reviewed like any other code.

## Consequences

Every contributor, human or assisted, works with the same rules, and the rules
evolve through pull requests. The configuration has to be kept up to date when
commands or conventions change, or it will mislead the assistants that read it.
