# 0013. One version for the whole repository

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

kubeink ships two components from one repository, each as its own container
image (ADR 0001). They are deployed together and only talk through the
`ClusterReport` resource (ADR 0002), so users install and upgrade them as one
product. Separate versions would force us to publish and test a compatibility
matrix between them. The Go module at the root also expects plain `vX.Y.Z`
tags.

## Decision

The repository has a single version, a single `CHANGELOG.md` and tags of the
form `vX.Y.Z`. Both images are published with that version. release-please
manages it as one package at the root and also writes it into
`agents/pyproject.toml` and `agents/uv.lock`. Before 1.0, a breaking change
bumps the minor version.

A future artifact that users install on its own, such as a client library,
would get its own version and tags.

## Consequences

Users see one number for the whole product and never have to match versions
of the two components. A release can include a component whose code did not
change, and the changelog mixes changes from both. Nobody edits the version
by hand.
