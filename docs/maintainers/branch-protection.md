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
| Block force pushes | Enabled |

Required status checks will be added when the CI workflow exists.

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
4. Resolve every conversation and squash-merge.
