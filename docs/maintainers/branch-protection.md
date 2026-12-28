# Branch protection

The `main` branch is protected by a repository ruleset. This document records
its configuration so that it can be reviewed and restored. Any change to the
ruleset must update this document in the same pull request, or in a pull
request opened right after the change.

## Ruleset `main`

| Setting | Value |
| --- | --- |
| Enforcement status | Active |
| Bypass list | Empty, including organization owners |
| Target | Default branch |

| Rule | Configuration |
| --- | --- |
| Restrict deletions | Enabled |
| Require linear history | Enabled |
| Require signed commits | Enabled |
| Require a pull request before merging | 0 required approvals, stale approvals dismissed on new commits, conversations must be resolved, squash is the only merge method |
| Require status checks to pass | `Lint`, `Unit tests`, `E2E tests`, `Agents`, `PR title`, `Images` and `Vulnerabilities`, each from the GitHub Actions app; branches must be up to date before merging; checks are also required on branch creation |
| Block force pushes | Enabled |

## Required status checks

Each required check is the name of a job in `.github/workflows/`:

| Check | Workflow | Job |
| --- | --- | --- |
| `Lint` | `lint.yml` | `lint` |
| `Unit tests` | `test.yml` | `test` |
| `E2E tests` | `test-e2e.yml` | `test-e2e` |
| `Agents` | `agents.yml` | `agents` |
| `PR title` | `pr-title.yml` | `pr-title` |
| `Images` | `images.yml` | `images` |
| `Vulnerabilities` | `vulncheck.yml` | `vulncheck` |

The checks are bound to the GitHub Actions app, so a status with the same
name reported by any other source does not satisfy them.

Renaming one of these jobs, or removing its workflow, must update the ruleset
and this document in the same pull request. Otherwise the ruleset waits for a
check that never reports, and every pull request is blocked.

Required workflows run on every pull request, without path filters. A
workflow that skips a pull request never reports its check, and the ruleset
blocks the merge.

`PR title` runs the same `conventional-pre-commit` hook, at the version pinned
in `.pre-commit-config.yaml`, that checks commit messages locally. Pull
request titles become the commit messages on `main`, and release-please reads
them to choose the next version.

`Images` is a summary job. It waits for the build of every image on every
platform and fails unless all of them succeeded. The ruleset requires it
instead of each matrix job, so adding an image or a platform does not change
the ruleset.

`Vulnerabilities` runs govulncheck, which fails only for known vulnerabilities
that the code can actually reach, in dependencies or in the Go standard
library. It also runs every day on `main`, because a vulnerability can be
published without any change to the code. While it fails, every pull request
is blocked until the vulnerable dependency or Go toolchain is updated.

## Approvals

The ruleset requires no approvals, no code owner review and no approval of
the last push. OpenSSF Scorecard scores this down in its Branch-Protection and
Code-Review checks, and the gap is accepted on purpose.

kubeink has one active maintainer. GitHub does not let authors approve their
own pull requests, so requiring an approval would block every change, and
approving from a second account would satisfy the rule without the
independent review it stands for. Until then, the required checks are the
gate: every change is signed, linted, tested, scanned for vulnerabilities and
built before it reaches `main`.

When a second maintainer reviews changes regularly, require one approval from
a code owner, with approval of the last push, and add a `CODEOWNERS` file.

## Pull request settings

Configured in **Settings** → **General** → **Pull Requests**:

- Only squash merging is allowed, and the commit message defaults to the pull
  request title and description.
- Pull request branches can always be updated from `main`.
- Head branches are deleted automatically after merging.

## Working with the protected branch

Every change reaches `main` through a pull request:

1. Create a branch from an up-to-date `main`.
2. Commit with a signature and a sign-off (`git commit -s`).
3. Open a pull request whose title follows
   [Conventional Commits](https://www.conventionalcommits.org/), because it
   becomes the commit message on `main`.
4. Wait for the required checks to pass. If `main` has moved on, use
   **Update branch** and wait for the checks to run again.
5. Resolve every conversation and squash-merge.
