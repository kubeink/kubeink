"""The mapping between real values and their aliases.

It never leaves the cluster and is never logged (docs/design/collection.md).
"""

import re
from typing import Annotated, Literal, Self

from pydantic import StringConstraints, model_validator

from kubeink_agents.base import MAX_TEXT_LENGTH, SCHEMA_VERSION, Model, SchemaVersion

AliasKind = Literal[
    "Node",
    "Namespace",
    "Workload",
    "Pod",
    "Claim",
    "StorageClass",
    "Registry",
    "Image",
    "Tag",
    "Host",
    "Address",
    "Email",
]

ALIAS_PREFIXES: dict[AliasKind, str] = {
    "Node": "NODE",
    "Namespace": "NS",
    "Workload": "WL",
    "Pod": "POD",
    "Claim": "PVC",
    "StorageClass": "SC",
    "Registry": "REGISTRY",
    "Image": "IMAGE",
    "Tag": "TAG",
    "Host": "HOST",
    "Address": "IP",
    "Email": "EMAIL",
}


def alias_for(kind: AliasKind, number: int) -> str:
    """Return the alias of a kind with a number, such as NODE_07."""
    if number < 1:
        msg = "alias numbers start at 1"
        raise ValueError(msg)
    return f"{ALIAS_PREFIXES[kind]}_{number:02d}"


class Entry(Model):
    kind: AliasKind
    alias: str
    value: Annotated[str, StringConstraints(min_length=1, max_length=MAX_TEXT_LENGTH)]

    @model_validator(mode="after")
    def _alias_matches_kind(self) -> Self:
        pattern = rf"{ALIAS_PREFIXES[self.kind]}_(0[1-9]|[1-9][0-9]+)"
        if re.fullmatch(pattern, self.alias) is None:
            msg = f"alias {self.alias!r} is not a valid alias of kind {self.kind}"
            raise ValueError(msg)
        return self


class AliasMapping(Model):
    schema_version: SchemaVersion = SCHEMA_VERSION
    entries: tuple[Entry, ...]

    @model_validator(mode="after")
    def _entries_are_unique(self) -> Self:
        aliases = [entry.alias for entry in self.entries]
        if len(set(aliases)) != len(aliases):
            msg = "each alias must appear once"
            raise ValueError(msg)
        values = [(entry.kind, entry.value) for entry in self.entries]
        if len(set(values)) != len(values):
            msg = "each value must have one alias per kind"
            raise ValueError(msg)
        return self
