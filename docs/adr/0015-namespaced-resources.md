# 0015. Namespaced custom resources

- **Status:** Accepted
- **Date:** 2026-12-28

## Context

`ReportProfile` and `ClusterReport` describe a whole cluster, which suggests
cluster-scoped resources. But profiles will reference Secrets with model
credentials, teams may need different profiles with different permissions,
and each report must be owned by its profile so that it is cleaned up with
it. Owner references only work within one namespace, or from a namespaced
object to a cluster-scoped owner.

## Decision

Both kinds are namespaced. A `ClusterReport` lives in the namespace of the
`ReportProfile` that created it and is owned by it. A profile only references
Secrets in its own namespace. The default installation uses the
`kubeink-system` namespace, and nothing prevents profiles in other namespaces.

## Consequences

Access is granted with ordinary namespaced RBAC, per team if needed, and
Secrets never cross namespaces. Deleting a profile deletes its reports through
garbage collection. Listing every report in the cluster needs
`--all-namespaces`, and the controller watches all namespaces.
