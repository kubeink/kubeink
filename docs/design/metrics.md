# kubeink metrics

- **Status:** Draft
- **Last reviewed:** 2027-01-01

The controller serves Prometheus metrics on the metrics endpoint of its
manager, over HTTPS on port 8443. Requests are authenticated and authorized:
the caller needs a token of an identity bound to the `kubeink-metrics-reader`
cluster role. The ServiceMonitor in `config/prometheus` scrapes the endpoint
with the Prometheus Operator.

Metric names are part of the public interface of kubeink. Renaming or
removing a metric, or changing its type or labels, is a breaking change.

## kubeink metrics

| Metric | Type | Description |
| --- | --- | --- |
| `kubeink_reportprofile_reports_created_total` | Counter | ClusterReports created by the ReportProfile controller. A report that already existed is not counted. |
| `kubeink_reportprofile_reports_deleted_total` | Counter | ClusterReports deleted because they were beyond the `reportHistoryLimit` of their profile. |
| `kubeink_reportprofile_report_creation_delay_seconds` | Histogram | Time between the scheduled time of a report and its creation. Buckets from 1 to 2048 seconds, doubling. |

The metrics have no per-profile or per-namespace labels, so their cardinality
does not grow with the number of profiles. The state of each profile is in its
status, and kube-state-metrics can export it with its custom resource state
configuration.

## controller-runtime metrics

The endpoint also serves the metrics of controller-runtime and of the Go
runtime. For the ReportProfile controller, the most useful are:

- `controller_runtime_reconcile_total{controller="reportprofile"}`, by
  result.
- `controller_runtime_reconcile_errors_total{controller="reportprofile"}`.
- `controller_runtime_reconcile_time_seconds{controller="reportprofile"}`.
- `workqueue_depth{name="reportprofile"}`.

## Examples

Reports created in the last day:

    increase(kubeink_reportprofile_reports_created_total[1d])

99th percentile of the creation delay over the last hour:

    histogram_quantile(0.99, sum by (le) (rate(kubeink_reportprofile_report_creation_delay_seconds_bucket[1h])))
