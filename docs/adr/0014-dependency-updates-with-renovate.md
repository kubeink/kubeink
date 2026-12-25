# 0014. Dependency updates with Renovate

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

Every dependency of kubeink is pinned: Go modules and Python packages in their
lock files, GitHub Actions by commit SHA, container base images by tag and
digest, and pre-commit hooks by commit SHA. Pins only stay safe if something
keeps them current. Dependabot cannot do it for this repository: it ignores
base images declared through `ARG`, may only update the first `FROM` of a
Dockerfile, and does not parse `COPY --from`. It also cannot update versions
and checksums kept in workflows or the `Makefile`.

## Decision

Renovate keeps dependencies up to date. Its configuration lives in
`.github/renovate.json`, extends `config:best-practices`, and groups updates
that must move together. Updates that need a decision, such as a new minor
version of Python, Go or the Kubernetes libraries, wait for approval in the
Dependency Dashboard.

Renovate runs self-hosted from a GitHub Actions workflow, with its own GitHub
App and the Renovate image pinned by digest, rather than through a hosted
service with write access to the repository. Dependabot alerts stay enabled
as an independent source of vulnerability reports.

## Consequences

Pinned versions, digests and SHAs are updated through reviewed pull requests
that pass the required checks. The project maintains one more workflow and
one more GitHub App, and contributors read the Dependency Dashboard to see
pending updates.
