# Renovate GitHub App

Dependency updates are opened by `kubeink-renovate`, a GitHub App owned by
the `kubeink` organization, as decided in ADR 0014. Renovate runs
self-hosted from `.github/workflows/renovate.yml`. This document records the
App's configuration so that it can be reviewed, rotated and restored.

## Why a separate App

`kubeink-release` and `kubeink-renovate` need different permissions.
Renovate must change workflow files and read Dependabot alerts; release-please
must not. One App per job keeps each credential to the minimum it needs, and
either can be revoked without affecting the other.

## Configuration

| Setting | Value |
| --- | --- |
| Owner | `kubeink` organization |
| Installable by | This account only |
| Installed on | `kubeink/kubeink` only |
| Webhook | Disabled |
| Bot user | `kubeink-renovate[bot]`, ID `373614091` |

| Repository permission | Access | Used for |
| --- | --- | --- |
| Administration | Read-only | Reading repository settings |
| Checks | Read and write | Reading and reporting check results |
| Commit statuses | Read and write | Reporting Renovate's own statuses, such as the minimum release age |
| Contents | Read and write | Update branches and signed commits |
| Dependabot alerts | Read-only | Opening security updates for reported vulnerabilities |
| Issues | Read and write | The Dependency Dashboard and labels |
| Pull requests | Read and write | Opening and updating update pull requests |
| Workflows | Read and write | Updating pinned actions in `.github/workflows/` |
| Metadata | Read-only | Required by GitHub for every App |

The `Merge queues` permission is not granted, because the repository does not
use a merge queue, and neither is any organization permission. The App has no
client secrets.

Renovate creates commits through the GitHub API (`platformCommit`), so GitHub
signs them as the bot and they satisfy the signed-commits rule.

## Credentials

The credentials live in the `renovate` environment of the repository.

| Setting | Value |
| --- | --- |
| Deployment branches | `main` only |
| Required reviewers | None |
| Wait timer | None |
| Administrators can bypass the rules | No |

| Name | Kind | Contents |
| --- | --- | --- |
| `RENOVATE_APP_CLIENT_ID` | Environment variable | The App's Client ID |
| `RENOVATE_APP_PRIVATE_KEY` | Environment secret | The App's private key |

The private key is not kept anywhere else. If it is lost, generate a new one.

## Dependabot

Dependabot alerts stay enabled as an independent source of vulnerability
reports. Dependabot security updates are disabled, because Renovate opens
those pull requests and two bots would duplicate them.

## Post-upgrade commands

Some pins need more than a new version: the checksum of a downloaded binary,
or a version range derived from the new version. After updating uv in
`setup-uv` or kind in `test-e2e.yml`, Renovate runs
`hack/renovate-post-upgrade.sh`, which reads the checksum that each project
publishes next to its release assets and writes it, together with
`required-version` and the `uv_build` requirement for uv.

Renovate only runs commands that match `RENOVATE_ALLOWED_COMMANDS` in
`renovate.yml`. That is global configuration, set by the workflow and not by
`.github/renovate.json`, so a pull request that changes the Renovate
configuration cannot make Renovate run any other command. The pattern accepts
only that script, the two dependencies it supports and a plain version.

To test the script locally, run it in the same Renovate image that the
workflow uses, with the version that is already pinned. It should leave the
working tree unchanged.

## Rotating the private key

1. In the App settings, open **Credentials**, then **Key pairs**, and
   generate a new private key.
2. Replace `RENOVATE_APP_PRIVATE_KEY` in the `renovate` environment with it.
3. Run the Renovate workflow on `main` with **Run workflow** and confirm that
   it succeeds.
4. Delete the old key in **Key pairs**, and delete the downloaded file.

Rotate the key at least once a year, and immediately if it may have been
exposed.
