"""Base model and field types shared by the snapshot and the mapping."""

from datetime import timedelta
from typing import Annotated, Literal

from pydantic import AfterValidator, AwareDatetime, BaseModel, ConfigDict, StringConstraints
from pydantic.alias_generators import to_camel

SchemaVersion = Literal["v1alpha1"]
SCHEMA_VERSION: SchemaVersion = "v1alpha1"
MAX_TEXT_LENGTH = 1024


class Model(BaseModel):
    """Frozen model that rejects unknown fields and uses camelCase in JSON.

    Validation errors never include the input, because it holds cluster data.
    """

    model_config = ConfigDict(
        frozen=True,
        extra="forbid",
        alias_generator=to_camel,
        validate_by_name=True,
        validate_by_alias=True,
        serialize_by_alias=True,
        hide_input_in_errors=True,
        json_schema_serialization_defaults_required=True,
    )


def _require_utc(value: AwareDatetime) -> AwareDatetime:
    if value.utcoffset() != timedelta(0):
        msg = "must be in UTC"
        raise ValueError(msg)
    return value


UtcDatetime = Annotated[AwareDatetime, AfterValidator(_require_utc)]
"""A point in time with an explicit UTC offset of zero."""

Name = Annotated[str, StringConstraints(min_length=1, max_length=253)]
"""A Kubernetes object name, at most a DNS subdomain long."""

Text = Annotated[str, StringConstraints(max_length=MAX_TEXT_LENGTH)]
"""Free text from the cluster, capped by the collectors."""
