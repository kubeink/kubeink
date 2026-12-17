# Contributing to kubeink

Thanks for your interest in kubeink. This guide explains how to set up a
development environment, how to check a change locally and what we expect
from a pull request.

## Before you start

- For bugs and small fixes, open a pull request directly or file an issue.
- For new features, API changes or anything that affects the CRDs, open an
  issue first so the design can be discussed before code is written.
  Significant decisions are recorded as ADRs in [`docs/adr`](docs/adr).
- Security issues follow a separate, private process described in
  [SECURITY.md](SECURITY.md). Do not open public issues for them.

## Repository layout

| Path | Contents |
| --- | --- |
| `cmd/` | Entry point of the operator |
| `config/` | Kustomize manifests for the operator |
| `hack/` | Development helpers, such as the license header for generated code |
| `test/` | End-to-end tests and test helpers for the operator |
| `agents/` | `kubeink-agents`, the Python multi-agent service |
| `docs/` | Design documents, ADRs and maintainer documentation |

The Go module lives at the repository root. The Python service is a
separate uv project in `agents/`.

## Development setup

You will need:

- [Go](https://go.dev/dl/), at the version in the `toolchain` line of
  `go.mod`.
- [uv](https://docs.astral.sh/uv/), in the range set by `required-version`
  in `agents/pyproject.toml`. uv installs the Python version pinned in
  `agents/.python-version`.
- [pre-commit](https://pre-commit.com/). We install it with
  `uv tool install pre-commit`.
- Docker, and [kind](https://kind.sigs.k8s.io/) for the end-to-end tests.

The other Go tools (controller-gen, kustomize, setup-envtest and
golangci-lint) are downloaded by `make` into `bin/` at the versions pinned
in the `Makefile`. You do not need to install them yourself.

Then, from the root of your clone:

```sh
pre-commit install
cd agents
uv sync
```

`pre-commit install` enables the Git hooks in your clone. They run on every
commit, check every commit message and run `make lint` before every push.
You only need to run it once per clone.

## Checking a change locally

For the operator, from the repository root:

| Command | What it does |
| --- | --- |
| `make build` | Generates code and manifests, and builds the manager |
| `make test` | Runs the unit tests with envtest |
| `make lint` | Runs golangci-lint with the logcheck plugin |
| `make test-e2e` | Runs the end-to-end tests in a kind cluster |

For the agents service, from `agents/`:

| Command | What it does |
| --- | --- |
| `uv run ruff format` | Formats the code |
| `uv run ruff check` | Runs the linter |
| `uv run mypy` | Checks the types in strict mode |
| `uv run pytest` | Runs the tests with branch coverage (90% minimum) |

To run every hook on the whole repository, as CI would see it:

```sh
pre-commit run --all-files
```

## Making a change

1. Fork the repository and create a branch from an up-to-date `main`.
   Maintainers can create branches in the repository directly.
2. Make your change, with tests. Code without tests will not be merged.
3. Check it locally with the commands above.
4. Update the documentation when behaviour changes.
5. Open a pull request and fill in the template.

### Commit messages

We use [Conventional Commits](https://www.conventionalcommits.org/). The
pre-commit hooks check every commit message, and the pull request title
becomes the commit message on `main`.

```
feat(agents): add the node health specialist
fix: handle clusters without metrics-server
docs: explain the pseudonymisation mapping
```

Common types are `feat`, `fix`, `docs`, `test`, `refactor`, `perf`,
`build`, `ci` and `chore`. Mark breaking changes with `!` after the type
(`feat(api)!: ...`) and describe them in the commit body.

### Developer Certificate of Origin

All commits must be signed off to certify that you wrote the change or have
the right to submit it under the project's license, as described in the
[Developer Certificate of Origin](https://developercertificate.org/):

```sh
git commit -s -m "feat(agents): add the node health specialist"
```

### Signed commits

The `main` branch only accepts signed commits. Configure Git to sign your
commits with a GPG or SSH key, and add that key to your GitHub account as a
signing key. GitHub documents both options in
[About commit signature verification](https://docs.github.com/en/authentication/managing-commit-signature-verification/about-commit-signature-verification).

Signing and signing off are different. The signature proves who made the
commit. The sign-off certifies the DCO. Every commit needs both.

### AI-assisted contributions

You may use AI coding assistants to help with a contribution. An assisted
change is held to the same standards as any other.

- **You are the author.** You must have read, understood and tested every
  line you submit, and be able to explain it during review.
- **Sign-off is yours alone.** Only a person can certify the DCO. Add your
  own sign-off with `git commit -s` once you have reviewed the change.
- **Verify before you report.** Do not file issues or security reports you
  have not reproduced yourself. Unverified reports will be closed.

### Code standards

- **Go:** `gofmt`, `golangci-lint` and the controller-runtime conventions.
- **Python:** `ruff` for linting and formatting, `mypy --strict`, and
  Pydantic models for every external input and output.
- **APIs:** CRD changes follow the Kubernetes API conventions. Fields are
  never removed or repurposed within a version.

## Pull request review

A maintainer will review your pull request. The required checks (`Lint`,
`Unit tests`, `E2E tests` and `Agents`) must pass, and the branch must be up
to date with `main` before it can be merged. We may ask for changes. Please
push them as new commits, so the review is easy to follow.

Pull requests are squash-merged, so the title must itself be a valid
Conventional Commit. How `main` is protected is described in
[`docs/maintainers/branch-protection.md`](docs/maintainers/branch-protection.md).

## License

By contributing, you agree that your contributions are licensed under the
[Apache License 2.0](LICENSE).
