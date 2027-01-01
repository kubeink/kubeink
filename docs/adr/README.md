# Architecture decision records

A record is immutable once accepted. To change a decision, add a new record
that supersedes the old one and update the status of both.

| ADR | Title | Status |
| --- | --- | --- |
| [0001](0001-go-operator-python-agents.md) | Go operator with a Python multi-agent service | Accepted |
| [0002](0002-clusterreport-contract.md) | The ClusterReport resource is the contract | Accepted |
| [0003](0003-deterministic-data.md) | Deterministic data, the model only interprets | Accepted |
| [0004](0004-reversible-pseudonymisation.md) | Reversible pseudonymisation before any model call | Accepted |
| [0005](0005-orchestrator-and-specialists.md) | An orchestrator with read-only specialist agents | Accepted |
| [0006](0006-ports-and-adapters.md) | Ports and adapters | Accepted |
| [0007](0007-report-storage.md) | Report storage and history | Proposed |
| [0008](0008-cli-as-kubectl-plugin.md) | A Go CLI that is also a kubectl plugin | Accepted |
| [0009](0009-no-ui-until-1-0.md) | No user interface until 1.0 | Accepted |
| [0010](0010-versioned-ai-assistant-configuration.md) | Versioned configuration for AI coding assistants | Accepted |
| [0011](0011-automated-releases.md) | Automated releases with release-please | Accepted |
| [0012](0012-github-main-repository.md) | GitHub as the main repository | Accepted |
| [0013](0013-single-version.md) | One version for the whole repository | Accepted |
| [0014](0014-dependency-updates-with-renovate.md) | Dependency updates with Renovate | Accepted |
| [0015](0015-namespaced-resources.md) | Namespaced custom resources | Accepted |
| [0016](0016-collectors-read-sources-directly.md) | Collectors read their sources directly | Accepted |

New records use [template.md](template.md).
