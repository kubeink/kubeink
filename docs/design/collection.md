# kubeink data collection

- **Status:** Draft
- **Last reviewed:** 2027-01-02

This document specifies how `kubeink-agents` gathers the data of a report and
how that data is pseudonymised before any model can see it. It applies ADR
0003 (deterministic data), ADR 0004 (reversible pseudonymisation), ADR 0006
(ports and adapters) and ADR 0016 (collectors read their sources directly).
It is the reference for the code in `agents/src/kubeink_agents/`, which must
not drift from it. Changes to collection change this document first, in the
same pull request.

## Scope

The first deliverable is a command that produces a pseudonymised snapshot of
the cluster for a period, and the mapping that reverses it:

```console
kubeink-agents collect --start 2026-12-01T05:00:00Z --end 2027-01-01T05:00:00Z --snapshot snapshot.json --mapping mapping.json
```

It runs in four steps:

1. **Collect.** The collectors read the Kubernetes API and Prometheus and
   return validated sections. The result is the raw snapshot, which exists
   only in memory.
2. **Pseudonymise.** Every identifier is replaced by an alias and free text is
   scrubbed. The result is the pseudonymised snapshot and the mapping.
3. **Check.** The pre-flight check searches the serialised snapshot for every
   real value in the mapping.
4. **Write.** Both files are created with mode `0600`. An existing file is
   never overwritten.

The raw snapshot is never written to disk, logged or sent anywhere. Watching
`ClusterReport` resources, calling models and rendering the report come later
and reuse these steps.

## What is collected

Only what a report needs is read. Labels, annotations, environment variables,
container arguments, ConfigMaps, Secrets and pod logs are never collected.

| Section | Source | Content |
| --- | --- | --- |
| `cluster` | Kubernetes API | Kubernetes version, platform (`kubernetes` or `openshift`) |
| `nodes` | Kubernetes API | Name, roles, `Ready` condition and pressure conditions, kubelet version, capacity and allocatable CPU, memory and pods, whether it is unschedulable |
| `workloads` | Kubernetes API | Deployments, StatefulSets and DaemonSets: kind, namespace, name, desired, ready and available replicas, container images |
| `pods` | Kubernetes API | Pods that are not ready at collection time: namespace, name, owner workload, phase, reason, restart count |
| `storage` | Kubernetes API | PersistentVolumeClaims: namespace, name, storage class, phase, requested and bound capacity |
| `events` | Kubernetes API | Warning events in the period: namespace, regarding object, reason, scrubbed note, count, last time seen |
| `usage` | Prometheus | Per node, the average and maximum CPU and memory utilisation over the period |

Sections for the control plane and certificates, autoscaling and OpenShift
cluster operators are added with the specialist agents that use them.

## Snapshot model

The snapshot is a tree of Pydantic models. All models are frozen and reject
unknown fields, so a collector cannot add data that this document does not
define.

| Field | Description |
| --- | --- |
| `schemaVersion` | `v1alpha1` |
| `period` | `start` (inclusive) and `end` (exclusive), copied from the request |
| `collectedAt` | When collection finished |
| `cluster`, `nodes`, `workloads`, `pods`, `storage`, `events`, `usage` | The sections above. A section that failed is empty. |
| `sections` | One entry per section: `name`, `status` (`Complete`, `Truncated` or `Failed`), the number of items left out when truncated, and a scrubbed error message when failed |

Conventions:

- CPU is an integer number of millicores, and memory and storage are integer
  numbers of bytes. Utilisation is a ratio from 0 to 1. Times are UTC.
- Every list is sorted by a fixed key, usually namespace and name, so the
  same cluster state gives the same snapshot except for `collectedAt`.
- Strings from the cluster are capped at 1024 characters. Lists are capped
  per section, and a capped section is marked `Truncated`.

| Section | Limit | Items kept |
| --- | --- | --- |
| `nodes`, `usage` | 1000 | The first ones in the order of the list |
| `workloads` | 2000 | The first ones in the order of the list |
| `pods` | 500 | The first ones in the order of the list |
| `storage` | 1000 | The first ones in the order of the list |
| `events` | 1000 | The most recent ones |

A new optional field keeps `v1alpha1`. Removing or renaming a field, or
changing its meaning, needs a new schema version. The JSON Schema generated
from the models is committed with the code, and CI fails if it is out of
date.

## Ports and collectors

The core defines two ports as `typing.Protocol` classes. Their methods are
asynchronous. Each one returns the validated items of one section, in any
order, and raises on failure. The collection step sorts the items, applies the
limits and records failures, so every adapter behaves the same.

- `KubernetesSource`: `cluster()`, `nodes()`, `workloads()`, `pods()`,
  `storage()` and `events(period)`.
- `MetricsSource`: `usage(period)`.

The collectors are the adapters that implement them:

- **Kubernetes.** Uses the official Python client, with the service account of
  `kubeink-agents` inside the cluster or a kubeconfig outside it. Lists are
  paginated with `limit` and `continue`, and every request has a timeout.
- **Prometheus.** Uses the HTTP API. The PromQL queries are a fixed set
  defined in code and evaluated as instant queries at the end of the period,
  with `_over_time` functions over its length, so results do not depend on
  when collection runs. The URL, the CA bundle and an optional bearer token
  file come from configuration, which covers the Thanos querier of OpenShift.

Tests use fake sources that implement the same ports, with no cluster and no
Prometheus. The read-only MCP servers of the agents will be built on these
same adapters (ADR 0016).

The `kubeink-agents` service account gets `get`, `list` and `watch` on the
resources in the table above and nothing else: no Secrets, no ConfigMaps, no
`pods/log` and no `pods/exec`.

## Pseudonymisation

### Aliases

| Kind | Alias | Applies to |
| --- | --- | --- |
| Node | `NODE_01` | Node names |
| Namespace | `NS_01` | Namespace names |
| Workload | `WL_01` | Deployment, StatefulSet and DaemonSet names, and pod owners |
| Pod | `POD_01` | Pod names |
| Claim | `PVC_01` | PersistentVolumeClaim names |
| StorageClass | `SC_01` | Storage class names |
| Registry | `REGISTRY_01` | Registry host and port of an image |
| Image | `IMAGE_01` | Repository path of an image |
| Tag | `TAG_01` | Image tags that are not a version number or `latest` |
| Host | `HOST_01` | Host names and domains found in free text |
| Address | `IP_01` | IPv4 and IPv6 addresses found in free text |
| Email | `EMAIL_01` | Email addresses found in free text |

Aliases are numbered per kind in the sorted order of the real values, with at
least two digits. The same value always gets the same alias within a
snapshot, so the model can follow a node from the node list to an event.
Image digests and version tags are kept, because they identify public
releases and not the platform.

A few names are kept as they are, because they carry meaning and reveal
nothing: the namespaces `default`, `kube-system`, `kube-public` and
`kube-node-lease`, namespaces that start with `openshift-` on OpenShift, the
registry hosts of public registries, and image repositories under
`registry.k8s.io` and `registry.redhat.io`, which hold only vendor images.
The list lives in code, and profiles will be able to extend it.

### Free text

Event notes and error messages are scrubbed in this order:

1. Every real value of the mapping is replaced by its alias, longest value
   first, so that a pod name is replaced before the workload name it
   contains.
2. URLs, email addresses, IPv4 and IPv6 addresses and host names are found
   with patterns and replaced by new aliases of their kind. Host names need
   at least two labels and an alphabetic last label, and public domains such
   as `k8s.io` are kept.
3. The result is capped at 1024 characters.

Rules can only recognise what they know. An error that quotes an internal
product name with no other marker still reaches the model, so profiles will
be able to add their own rules.

### Mapping

The mapping lists every alias with its kind and real value:

```json
{
  "schemaVersion": "v1alpha1",
  "entries": [
    {"kind": "Node", "alias": "NODE_01", "value": "worker-a.prod.example.internal"},
    {"kind": "Namespace", "alias": "NS_01", "value": "payments"}
  ]
}
```

It never leaves the cluster and is never logged. `restore` replaces aliases
with real values when the report is rendered. It matches only whole aliases,
so `NODE_1` never matches inside `NODE_10`.

## Pre-flight check

Before data leaves the pseudonymisation layer, which today means before the
snapshot file is written and later means before every model request, the
serialised payload is searched for every real value in the mapping:

- The search ignores case and matches whole tokens, where letters, digits
  and `_` are token characters. A value therefore never matches inside an
  alias or inside a longer word, but it does match next to `-`, `.` or `/`.
- Any match fails the run. Nothing is written, the command exits with status
  1, and the error names the alias and the JSON path, never the value.
- The check cannot be disabled. A short value that also appears as an
  ordinary word fails the run, and that false positive is accepted.

## Failures and logs

- Sections are collected concurrently. One that fails is marked `Failed` and
  the others are still collected. A source that returns duplicate items, other
  than events, fails its section.
- The command exits with status 1 when no section succeeds or the pre-flight
  check fails, and with status 2 on invalid arguments.
- Each request times out after 30 seconds and the whole collection after 5
  minutes. Sections still running at that point are marked `Failed`, and those
  already collected are kept.
- Logs are JSON lines on standard error. They contain aliases, counts and
  timings, never real values or response bodies.

## Testing

- Unit tests run each step against fake sources.
- Property tests generate snapshots with Hypothesis and check that no real
  value survives pseudonymisation, that `restore` returns the original data
  when the free text fits the length cap, and that the same input always
  gives the same output.
- The free text rules have table tests with real examples of event messages.
- An end-to-end test runs `collect` against kind with Prometheus.

## Open questions

- Aliases are stable within a snapshot only. Keeping them stable across the
  reports of a profile needs the mapping to be stored, which depends on
  ADR 0007.
- The fields of `ReportProfile` for safe names and custom scrubbing rules.
