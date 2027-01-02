import json
from pathlib import Path

import pytest

from kubeink_agents.base import Model
from kubeink_agents.schema import SCHEMAS, main, render
from kubeink_agents.snapshot import Snapshot

SCHEMAS_DIR = Path(__file__).parents[1] / "schemas"


@pytest.mark.parametrize(("name", "model"), SCHEMAS.items())
def test_committed_schema_is_up_to_date(name: str, model: type[Model]) -> None:
    committed = (SCHEMAS_DIR / name).read_text(encoding="utf-8")

    assert committed == render(model), (
        "run `uv run python -m kubeink_agents.schema schemas` and commit the result"
    )


def test_no_other_schemas_are_committed() -> None:
    assert {path.name for path in SCHEMAS_DIR.glob("*.json")} == set(SCHEMAS)


def test_main_writes_every_schema(tmp_path: Path) -> None:
    main([str(tmp_path)])

    written = {path.name: path.read_text(encoding="utf-8") for path in tmp_path.iterdir()}
    assert written == {name: render(model) for name, model in SCHEMAS.items()}


def test_schema_describes_the_written_json() -> None:
    schema = json.loads(render(Snapshot))

    assert schema["$schema"] == "https://json-schema.org/draft/2020-12/schema"
    assert schema["additionalProperties"] is False
    assert schema["properties"]["schemaVersion"]["const"] == "v1alpha1"
    assert set(schema["required"]) == set(schema["properties"])
