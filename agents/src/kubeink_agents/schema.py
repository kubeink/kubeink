"""JSON Schemas of the files that kubeink-agents writes.

The schemas are generated from the models and committed in agents/schemas.
"""

import argparse
import json
from collections.abc import Sequence
from pathlib import Path

from pydantic.json_schema import GenerateJsonSchema

from kubeink_agents.base import SCHEMA_VERSION, Model
from kubeink_agents.mapping import AliasMapping
from kubeink_agents.snapshot import Snapshot

SCHEMAS: dict[str, type[Model]] = {
    f"snapshot-{SCHEMA_VERSION}.json": Snapshot,
    f"mapping-{SCHEMA_VERSION}.json": AliasMapping,
}


def render(model: type[Model]) -> str:
    """Return the JSON Schema of the JSON that a model writes, as file content."""
    schema = {
        "$schema": GenerateJsonSchema.schema_dialect,
        **model.model_json_schema(mode="serialization"),
    }
    return json.dumps(schema, indent=2) + "\n"


def main(argv: Sequence[str] | None = None) -> None:
    """Write every schema to a directory."""
    parser = argparse.ArgumentParser(
        prog="python -m kubeink_agents.schema",
        description="Generate the JSON Schemas of the snapshot and the mapping.",
    )
    parser.add_argument("directory", type=Path, help="existing directory to write to")
    directory: Path = parser.parse_args(argv).directory
    for name, model in SCHEMAS.items():
        (directory / name).write_text(render(model), encoding="utf-8")


if __name__ == "__main__":
    main()
