#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.14"
# ///
"""Format and check a file after Claude Code edits it.

Claude Code runs this PostToolUse hook after the Edit and Write tools. It
formats the edited file and runs the fast checks for its language. When a
check fails, the hook exits with status 2, so Claude sees the output and can
fix the problem in the same turn.
"""

import json
import os
import subprocess
import sys
from pathlib import Path

# `uv run --script` runs this hook in its own virtual environment and sets
# VIRTUAL_ENV. The commands below must use the project's environment instead,
# so the variable is not passed on to them.
CHILD_ENV = {key: value for key, value in os.environ.items() if key != "VIRTUAL_ENV"}


def run(command: list[str], cwd: Path) -> str | None:
    """Run a command and return its output if it fails."""
    result = subprocess.run(
        command, cwd=cwd, env=CHILD_ENV, capture_output=True, text=True, check=False
    )
    if result.returncode == 0:
        return None
    output = (result.stdout + result.stderr).strip()
    return f"$ {' '.join(command)}\n{output}"


def main() -> int:
    event = json.load(sys.stdin)
    file_path = event.get("tool_input", {}).get("file_path")
    if not file_path:
        return 0

    project_dir = Path(os.environ.get("CLAUDE_PROJECT_DIR", event.get("cwd", "."))).resolve()
    path = Path(file_path).resolve()
    if not path.is_file() or not path.is_relative_to(project_dir):
        return 0
    relative = path.relative_to(project_dir)

    failures: list[str | None] = []
    if path.suffix == ".go":
        failures.append(run(["gofmt", "-l", "-w", str(relative)], project_dir))
        failures.append(run(["go", "vet", f"./{relative.parent}"], project_dir))
    elif path.suffix == ".py" and relative.parts[0] == "agents":
        agents_dir = project_dir / "agents"
        target = str(path.relative_to(agents_dir))
        failures.append(run(["uv", "run", "ruff", "format", target], agents_dir))
        failures.append(run(["uv", "run", "ruff", "check", "--fix", target], agents_dir))

    messages = [failure for failure in failures if failure]
    if messages:
        print("\n\n".join(messages), file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
