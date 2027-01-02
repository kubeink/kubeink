import pytest
from pydantic import ValidationError

from kubeink_agents.mapping import AliasKind, AliasMapping, Entry, alias_for

REAL_NAME = "worker-a.prod.example.internal"


@pytest.mark.parametrize(
    ("kind", "number", "alias"),
    [
        ("Node", 1, "NODE_01"),
        ("Namespace", 12, "NS_12"),
        ("Claim", 7, "PVC_07"),
        ("Address", 100, "IP_100"),
    ],
)
def test_alias_for_formats_the_number(kind: AliasKind, number: int, alias: str) -> None:
    assert alias_for(kind, number) == alias


def test_alias_numbers_start_at_one() -> None:
    with pytest.raises(ValueError, match="start at 1"):
        alias_for("Node", 0)


def test_mapping_round_trips_through_json() -> None:
    original = AliasMapping(
        entries=(
            Entry(kind="Node", alias="NODE_01", value=REAL_NAME),
            Entry(kind="Namespace", alias="NS_01", value="payments"),
        )
    )

    assert AliasMapping.model_validate_json(original.model_dump_json()) == original


@pytest.mark.parametrize("alias", ["NS_01", "NODE_1", "NODE_00", "NODE_007", "node_01", "NODE_01x"])
def test_alias_must_match_its_kind(alias: str) -> None:
    with pytest.raises(ValidationError, match="not a valid alias of kind Node"):
        Entry(kind="Node", alias=alias, value=REAL_NAME)


def test_aliases_must_be_unique() -> None:
    with pytest.raises(ValidationError, match="each alias must appear once"):
        AliasMapping(
            entries=(
                Entry(kind="Node", alias="NODE_01", value=REAL_NAME),
                Entry(kind="Node", alias="NODE_01", value="worker-b"),
            )
        )


def test_a_value_has_one_alias_per_kind() -> None:
    with pytest.raises(ValidationError, match="one alias per kind"):
        AliasMapping(
            entries=(
                Entry(kind="Node", alias="NODE_01", value=REAL_NAME),
                Entry(kind="Node", alias="NODE_02", value=REAL_NAME),
            )
        )


def test_a_value_can_have_aliases_of_different_kinds() -> None:
    mapping = AliasMapping(
        entries=(
            Entry(kind="Namespace", alias="NS_01", value="web"),
            Entry(kind="Workload", alias="WL_01", value="web"),
        )
    )

    assert len(mapping.entries) == 2


def test_errors_do_not_include_the_value() -> None:
    with pytest.raises(ValidationError) as caught:
        Entry(kind="Namespace", alias="NS_01", value="payments" * 200)

    assert "payments" not in str(caught.value)
