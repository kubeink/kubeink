# kubeink API v1alpha1

- **Status:** Draft
- **Last reviewed:** 2026-12-31

This document specifies the custom resources of kubeink in the
`kubeink.org/v1alpha1` API. It is the reference for the Go types in
`api/v1alpha1/`, which must not drift from it. Changes to the API change this
document first, in the same pull request.

The API grows with the project. Each field is added in the phase that first
uses it, as an optional field, so that existing resources stay valid. Fields
that are planned but not yet part of the API are listed under
[Not yet in the API](#not-yet-in-the-api).

## Conventions

- Both kinds are namespaced (ADR 0015). A `ClusterReport` lives in the
  namespace of the `ReportProfile` that created it.
- `spec` is the desired state and `status` the observed state. Status is
  reported through `metav1.Condition` entries, never through a `phase` field.
- Timestamps are `metav1.Time`, in UTC.
- Every field has one writer. The controller writes the spec of a
  `ClusterReport` and the status of a `ReportProfile`; the agents write the
  status of a `ClusterReport` with server-side apply (ADR 0002).
- What can be expressed in the CRD schema and in CEL is rejected by the API
  server, so no webhook is needed. Checks that need code, such as parsing a
  cron expression or looking up a time zone, are made by the controller and
  reported in a condition, as Kubernetes does for `CronJob`.
- Both kinds belong to the `kubeink` category, so `kubectl get kubeink` lists
  them together.

## ReportProfile

A `ReportProfile` is written by users. It declares when reports are produced.
Later phases add what they include, how data is redacted and which model
writes them.

```yaml
apiVersion: kubeink.org/v1alpha1
kind: ReportProfile
metadata:
  name: monthly
  namespace: kubeink-system
spec:
  schedule: "0 6 1 * *"
  timeZone: Europe/Madrid
  suspend: false
  reportHistoryLimit: 12
```

### Spec

| Field | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `schedule` | string | Yes | | Standard five-field cron expression, as in a `CronJob`, or a macro such as `@monthly`. Each scheduled time triggers one report. |
| `timeZone` | string | No | `Etc/UTC` | IANA time zone in which `schedule` is evaluated. |
| `suspend` | bool | No | `false` | When `true`, no new reports are created. Existing reports are not affected. |
| `reportHistoryLimit` | int32 | No | `12` | Number of `ClusterReport` objects of this profile to keep, from 1 to 100. Older ones are deleted. |

Rejected by the API server:

- A profile name longer than 52 characters, so that report names fit in 63.
- An empty `schedule`, one longer than 100 characters, or one that starts
  with `CRON_TZ=` or `TZ=`, because the time zone has its own field.
- An empty `timeZone`, or one longer than 64 characters.
- A `reportHistoryLimit` outside 1 to 100.

Reported by the controller in the `Ready` condition, with reason
`InvalidSpec`:

- A `schedule` that is not a valid cron expression or macro. Seconds are not
  supported.
- A `schedule` with no time in the next five years, such as `0 0 30 2 *`, or
  with more than five years between two of its times.
- A `timeZone` that is not an IANA name in the time zone database. `Local` is
  rejected, because it would depend on the machine the controller runs on.

The controller uses the same cron parser as the Kubernetes `CronJob`
controller, so a schedule means the same in both. It embeds the time zone
database, so time zones do not depend on the image or the host.

### Status

| Field | Type | Description |
| --- | --- | --- |
| `observedGeneration` | int64 | Generation of the spec the controller last acted on. |
| `lastScheduleTime` | Time | Scheduled time of the most recent report created. |
| `nextScheduleTime` | Time | Next scheduled time, or empty while suspended or invalid. |
| `lastReportName` | string | Name of the most recent `ClusterReport`. |
| `conditions` | []Condition | See below. |

Conditions:

- `Ready`: `True` with reason `Scheduled` when the spec is valid and the
  profile is scheduled. `False` with reason `Suspended` while suspended, or
  `InvalidSpec` with a message when the spec cannot be scheduled.

### Behaviour

At each scheduled time, the controller creates a `ClusterReport` that covers
the period from the previous time of the schedule to this one. Only scheduled
times after the profile was created produce reports.

The report is named `<profile>-<unix seconds of the scheduled time>`, owned by
the profile and labelled with its name. If the controller restarts and
retries, the name is the same and the create is rejected as a duplicate, so a
scheduled time never produces two reports.

Missed schedules are not backfilled. If the controller was down, or the
profile was suspended, across several scheduled times, it creates one report
for the most recent of them only. That report still covers one schedule
interval, so the periods of the earlier missed times are not reported.

On every reconcile, the controller deletes the reports of the profile
beyond `reportHistoryLimit`, those with the oldest period first. Only reports
owned by the profile count, so a report created by hand with the same label
is never deleted.

The controller records events on the profile, which `kubectl describe
reportprofile` shows:

- `Scheduled`, `Suspended` or `InvalidSpec` when the reason or message of the
  `Ready` condition changes. `InvalidSpec` is a warning.
- `ReportCreated` and `ReportDeleted` for each report it creates or deletes,
  with the report as the related object.

## ClusterReport

A `ClusterReport` is one run of a profile. The controller creates it, owned by
its `ReportProfile`, and never changes its spec afterwards. It is the contract
between the controller and the agents, and the audit record of the report.

```yaml
apiVersion: kubeink.org/v1alpha1
kind: ClusterReport
metadata:
  name: monthly-1767243600
  namespace: kubeink-system
  labels:
    kubeink.org/profile: monthly
  ownerReferences:
    - apiVersion: kubeink.org/v1alpha1
      kind: ReportProfile
      name: monthly
      controller: true
spec:
  profileName: monthly
  trigger: Schedule
  period:
    start: "2025-12-01T05:00:00Z"
    end: "2026-01-01T05:00:00Z"
```

### Spec

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `profileName` | string | Yes | Name of the `ReportProfile` in the same namespace. |
| `trigger` | string | Yes | What started the run. `Schedule` is the only value in this version. |
| `period.start` | Time | Yes | Start of the period the report covers, inclusive. |
| `period.end` | Time | Yes | End of the period the report covers, exclusive. |

Rejected by the API server:

- Any change to the spec after creation.
- An empty `profileName`, or one longer than 52 characters.
- A `trigger` other than `Schedule`.
- A `period.end` that is not after `period.start`.

### Status

Written by the agents in later phases.

| Field | Type | Description |
| --- | --- | --- |
| `startTime` | Time | When the agents started the run. |
| `completionTime` | Time | When the run finished, successfully or not. |
| `conditions` | []Condition | See below. |

Conditions:

- `Completed`: `True` with reason `Succeeded` when the report was rendered
  and stored, `True` with reason `Failed` and a message when the run gave up.
  Absent while the report is pending or running.

A report without conditions is pending. If the agents are not running,
reports stay pending and the controller keeps creating new ones on schedule.

### Labels

- `kubeink.org/profile`: name of the profile, so that `kubectl get
  clusterreports -l kubeink.org/profile=monthly` lists the reports of one
  profile.

## Access

The installation creates the cluster roles below, with the `kubeink-` prefix.
They are not aggregated into the built-in `view`, `edit` and `admin` roles,
because a report gathers data from the whole cluster: anyone who can create a
`ReportProfile` in a namespace can read cluster-wide data in its reports.
Cluster administrators grant these roles explicitly, usually per namespace
with a `RoleBinding`.

| Role | Grants |
| --- | --- |
| `reportprofile-viewer-role` | Read profiles and their status. |
| `reportprofile-editor-role` | Create, change and delete profiles. |
| `reportprofile-admin-role` | All verbs on profiles. |
| `clusterreport-viewer-role` | Read reports and their status. |
| `clusterreport-admin-role` | Read and delete reports. |
| `agents-role` | Read reports and patch their status. Bound to the `kubeink-agents` service account. |

No role grants `create` or `update` on reports to users: only the controller
creates them, and only the agents write their status. The immutability of the
spec is also enforced by the API server, so RBAC is a second line of defence.

## Not yet in the API

These are planned and will be added as optional fields when their phase
starts:

- `ReportProfile`: sections to include and exclude, redaction rules, model
  provider and credentials, output format, language and tone, and event
  triggers.
- `ClusterReport`: location of the stored result, findings per section,
  verification results, approval and delivery.
- Manual runs started from the CLI, with `trigger: Manual`.
