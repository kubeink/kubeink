# Release GitHub App

Releases are created by `kubeink-release`, a GitHub App owned by the
`kubeink` organization, as decided in ADR 0011. This document records its
configuration so that it can be reviewed, rotated and restored.

## Why an App

Pull requests opened with the default `GITHUB_TOKEN` do not trigger
workflows, so a release pull request would never get the required checks.
A personal access token would act with a maintainer's own access and depend
on that person. The App has its own identity, the minimum permissions and
short-lived installation tokens.

## Configuration

| Setting | Value |
| --- | --- |
| Owner | `kubeink` organization |
| Installable by | This account only |
| Installed on | `kubeink/kubeink` only |
| Webhook | Disabled |

| Repository permission | Access | Used for |
| --- | --- | --- |
| Contents | Read and write | Release branch, tags and releases |
| Issues | Read and write | The `autorelease` labels on release pull requests |
| Pull requests | Read and write | Opening and updating the release pull request |
| Metadata | Read-only | Required by GitHub for every App |

No organization or account permissions are granted. The App has no client
secrets, because it never acts on behalf of a user.

## Credentials

The credentials live in the `release` environment of the repository.

| Setting | Value |
| --- | --- |
| Deployment branches | `main` only |
| Required reviewers | None |
| Wait timer | None |
| Administrators can bypass the rules | No |

Workflows on any other branch, including pull requests, cannot read the
environment, and neither can administrators. Approval happens when a
maintainer merges the release pull request, so the environment adds no
reviewers.

| Name | Kind | Contents |
| --- | --- | --- |
| `RELEASE_APP_CLIENT_ID` | Environment variable | The App's Client ID |
| `RELEASE_APP_PRIVATE_KEY` | Environment secret | The App's private key |

Workflows exchange the private key for an installation token with
`actions/create-github-app-token`. The token expires after one hour.

The private key is not kept anywhere else. If it is lost, generate a new one.

## Rotating the private key

1. In the App settings, open **Credentials**, then **Key pairs**, and
   generate a new private key.
2. Replace `RELEASE_APP_PRIVATE_KEY` in the `release` environment with it.
3. Run the release workflow on `main` and confirm that it succeeds.
4. Delete the old key in **Key pairs**, and delete the downloaded file.

Rotate the key at least once a year, and immediately if it may have been
exposed.
