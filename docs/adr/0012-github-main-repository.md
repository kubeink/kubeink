# 0012. GitHub as the main repository

- **Status:** Accepted
- **Date:** 2026-11-28

## Context

The project needs a home for its code, issues, pull requests, container
images, releases and documentation. Most cloud native projects live on GitHub,
which is where users and contributors look for them, and the maintainers know
its tooling well.

## Decision

The main repository is `kubeink/kubeink` on GitHub. Container images are
published to GitHub Container Registry, CI runs on GitHub Actions, and
releases are published as GitHub releases.

## Consequences

The project is easy to find and to contribute to, and every piece of the
workflow lives in one place with one set of permissions. The project depends on
a single platform, so moving away from GitHub later would mean migrating CI,
images and releases together.
