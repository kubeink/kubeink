# 0011. Automated releases with release-please

- **Status:** Accepted
- **Date:** 2026-11-28

## Context

Releasing by hand means deciding the next version, writing the changelog and
tagging the right commit, every time and for several artifacts. It is slow and
easy to get wrong, and a wrong tag on a security-sensitive project is hard to
undo.

## Decision

Releases are automated with release-please. It reads the Conventional Commits
on `main`, keeps a release pull request open with the next version and the
generated changelog, and tags the release when that pull request is merged. It
acts through a dedicated GitHub App, not through the default workflow token.

## Consequences

Versions follow semantic versioning from the commit history, and every release
has a changelog. Commit messages and pull request titles must follow
Conventional Commits, which CI enforces. The GitHub App is one more credential
to protect.
