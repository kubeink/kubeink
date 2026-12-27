#!/usr/bin/env bash
# Runs once, as the vscode user, after the dev container is created: installs
# the Git hooks and the virtual environment of kubeink-agents.
set -euo pipefail

pre-commit install
(cd agents && uv sync)
