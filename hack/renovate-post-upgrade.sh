#!/usr/bin/env bash
# Renovate runs this script after it updates one of the dependencies below, to
# update what it cannot update by itself:
#
#   astral-sh/uv            SHA-256 of the uv archive that setup-uv downloads,
#                           required-version and the uv_build requirement
#   kubernetes-sigs/kind    SHA-256 of the kind binary for linux/amd64
#
# Usage: hack/renovate-post-upgrade.sh <dependency> <new version>
#
# The checksums come from the files that each project publishes next to its
# release assets. Review them in the pull request like any other change.
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "usage: $0 <dependency> <new version>" >&2
  exit 2
fi

dep="$1"
version="$2"

# Prints the SHA-256 published at the given URL, and fails unless it is one.
published_sha256() {
  local sum
  sum="$(curl --fail --silent --show-error --location --proto '=https' "$1" | awk '{print $1}')"
  if [[ ! "$sum" =~ ^[0-9a-f]{64}$ ]]; then
    echo "error: no SHA-256 found at $1" >&2
    exit 1
  fi
  printf '%s\n' "$sum"
}

case "$dep" in
  astral-sh/uv)
    sum="$(published_sha256 "https://github.com/astral-sh/uv/releases/download/${version}/uv-x86_64-unknown-linux-gnu.tar.gz.sha256")"
    sed -E -i "s/^([[:space:]]*checksum: \")[0-9a-f]{64}(\")$/\1${sum}\2/" \
      .github/workflows/agents.yml .github/workflows/pr-title.yml

    # Match whole lines only: "uv_build" also appears as the build-backend.
    IFS=. read -r major minor _ <<< "$version"
    next_minor="${major}.$((minor + 1))"
    sed -E -i \
      -e "s/^required-version = \".*\"$/required-version = \">=${version},<${next_minor}\"/" \
      -e "s/^requires = \[\"uv_build[^\"]*\"\]$/requires = [\"uv_build>=${version},<${next_minor}.0\"]/" \
      agents/pyproject.toml
    ;;
  kubernetes-sigs/kind)
    sum="$(published_sha256 "https://github.com/kubernetes-sigs/kind/releases/download/${version}/kind-linux-amd64.sha256sum")"
    sed -E -i "s/^([[:space:]]*KIND_SHA256: )[0-9a-f]{64}$/\1${sum}/" \
      .github/workflows/test-e2e.yml
    ;;
  *)
    echo "error: no post-upgrade steps for ${dep}" >&2
    exit 2
    ;;
esac
