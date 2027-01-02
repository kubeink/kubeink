"""The snapshot of a cluster for one report period.

The fields, units and rules are specified in docs/design/collection.md.
"""

from collections.abc import Sequence
from datetime import datetime
from itertools import pairwise
from typing import Annotated, Literal, Self

from pydantic import Field, StringConstraints, model_validator

from kubeink_agents.base import SCHEMA_VERSION, Model, Name, SchemaVersion, Text, UtcDatetime

Count = Annotated[int, Field(ge=0)]
Millicores = Annotated[int, Field(ge=0)]
Bytes = Annotated[int, Field(ge=0)]
Ratio = Annotated[float, Field(ge=0, le=1)]

SectionName = Literal["cluster", "nodes", "workloads", "pods", "storage", "events", "usage"]
SECTION_NAMES: tuple[SectionName, ...] = (
    "cluster",
    "nodes",
    "workloads",
    "pods",
    "storage",
    "events",
    "usage",
)

WorkloadKind = Literal["Deployment", "StatefulSet", "DaemonSet"]


class Period(Model):
    """The period a report covers: start inclusive, end exclusive."""

    start: UtcDatetime
    end: UtcDatetime

    @model_validator(mode="after")
    def _end_after_start(self) -> Self:
        if self.end <= self.start:
            msg = "end must be after start"
            raise ValueError(msg)
        return self


class Cluster(Model):
    kubernetes_version: Annotated[str, StringConstraints(min_length=1, max_length=64)]
    platform: Literal["kubernetes", "openshift"]


class Resources(Model):
    cpu: Millicores
    memory: Bytes
    pods: Count


class Node(Model):
    name: Name
    roles: tuple[Name, ...]
    ready: bool
    pressure: tuple[Literal["DiskPressure", "MemoryPressure", "PIDPressure"], ...]
    kubelet_version: Annotated[str, StringConstraints(min_length=1, max_length=64)]
    capacity: Resources
    allocatable: Resources
    unschedulable: bool

    @property
    def sort_key(self) -> tuple[str]:
        return (self.name,)


class Image(Model):
    """A container image reference, split so that each part can be pseudonymised."""

    registry: Annotated[str, StringConstraints(min_length=1, max_length=255)]
    repository: Annotated[str, StringConstraints(min_length=1, max_length=255)]
    tag: Annotated[str, StringConstraints(min_length=1, max_length=128)] | None = None
    digest: Annotated[str, StringConstraints(pattern=r"^sha256:[0-9a-f]{64}$")] | None = None


class Workload(Model):
    kind: WorkloadKind
    namespace: Name
    name: Name
    desired: Count
    ready: Count
    available: Count
    images: tuple[Image, ...]

    @property
    def sort_key(self) -> tuple[str, str, str]:
        return (self.namespace, self.kind, self.name)


class WorkloadRef(Model):
    kind: WorkloadKind
    name: Name


class Pod(Model):
    namespace: Name
    name: Name
    owner: WorkloadRef | None = None
    phase: Literal["Pending", "Running", "Succeeded", "Failed", "Unknown"]
    reason: Text | None = None
    restarts: Count

    @property
    def sort_key(self) -> tuple[str, str]:
        return (self.namespace, self.name)


class Claim(Model):
    namespace: Name
    name: Name
    storage_class: Name | None = None
    phase: Literal["Pending", "Bound", "Lost"]
    requested: Bytes
    capacity: Bytes | None = None

    @property
    def sort_key(self) -> tuple[str, str]:
        return (self.namespace, self.name)


class ObjectRef(Model):
    kind: Annotated[str, StringConstraints(min_length=1, max_length=63)]
    namespace: Name | None = None
    name: Name


class Event(Model):
    namespace: Name
    regarding: ObjectRef
    reason: Annotated[str, StringConstraints(max_length=128)]
    note: Text
    count: Annotated[int, Field(ge=1)]
    last_seen: UtcDatetime

    @property
    def sort_key(self) -> tuple[datetime, str, str, str, str, str, int]:
        regarding = self.regarding
        return (
            self.last_seen,
            self.namespace,
            regarding.kind,
            regarding.name,
            self.reason,
            self.note,
            self.count,
        )


class NodeUsage(Model):
    node: Name
    cpu_average: Ratio
    cpu_max: Ratio
    memory_average: Ratio
    memory_max: Ratio

    @property
    def sort_key(self) -> tuple[str]:
        return (self.node,)


Item = Node | Workload | Pod | Claim | Event | NodeUsage
"""An element of a list section. Its sort_key fixes the order of the list."""


class SectionStatus(Model):
    name: SectionName
    status: Literal["Complete", "Truncated", "Failed"]
    omitted: Count = 0
    error: Text | None = None

    @model_validator(mode="after")
    def _fields_match_status(self) -> Self:
        if (self.status == "Truncated") != (self.omitted > 0):
            msg = "omitted must be positive exactly when the status is Truncated"
            raise ValueError(msg)
        if (self.status == "Failed") != (self.error is not None):
            msg = "error must be set exactly when the status is Failed"
            raise ValueError(msg)
        return self


def _check_order(field: str, items: Sequence[Item]) -> None:
    if any(a.sort_key >= b.sort_key for a, b in pairwise(items)):
        msg = f"{field} must be sorted, without duplicates"
        raise ValueError(msg)


class Snapshot(Model):
    """The data of one report, before or after pseudonymisation."""

    schema_version: SchemaVersion = SCHEMA_VERSION
    period: Period
    collected_at: UtcDatetime
    cluster: Cluster | None = None
    nodes: tuple[Node, ...] = ()
    workloads: tuple[Workload, ...] = ()
    pods: tuple[Pod, ...] = ()
    storage: tuple[Claim, ...] = ()
    events: tuple[Event, ...] = ()
    usage: tuple[NodeUsage, ...] = ()
    sections: tuple[SectionStatus, ...]

    @model_validator(mode="after")
    def _check_sections(self) -> Self:
        if tuple(section.name for section in self.sections) != SECTION_NAMES:
            msg = f"sections must list {', '.join(SECTION_NAMES)} once each, in that order"
            raise ValueError(msg)
        for section in self.sections:
            data = getattr(self, section.name)
            if section.status == "Failed" and data:
                msg = f"section {section.name} failed, so it must be empty"
                raise ValueError(msg)
        return self

    @model_validator(mode="after")
    def _check_ordering(self) -> Self:
        _check_order("nodes", self.nodes)
        _check_order("workloads", self.workloads)
        _check_order("pods", self.pods)
        _check_order("storage", self.storage)
        _check_order("usage", self.usage)
        if any(a.sort_key > b.sort_key for a, b in pairwise(self.events)):
            msg = "events must be sorted, first by lastSeen"
            raise ValueError(msg)
        return self
