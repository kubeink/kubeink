"""The collection step: runs the collectors and builds the raw snapshot.

The raw snapshot holds real names. It exists only in memory and must never be
written, logged or sent anywhere (docs/design/collection.md).
"""

import asyncio
from collections.abc import Awaitable, Callable, Sequence
from datetime import UTC, datetime

from kubeink_agents.base import MAX_TEXT_LENGTH
from kubeink_agents.snapshot import (
    Cluster,
    Item,
    Period,
    SectionName,
    SectionStatus,
    Snapshot,
)
from kubeink_agents.sources import KubernetesSource, MetricsSource

COLLECTION_TIMEOUT_SECONDS = 300.0

MAX_NODES = 1000
MAX_WORKLOADS = 2000
MAX_PODS = 500
MAX_CLAIMS = 1000
MAX_EVENTS = 1000


def _utc_now() -> datetime:
    return datetime.now(UTC)


def _failed(name: SectionName, error: Exception) -> SectionStatus:
    message = f"{type(error).__name__}: {error}" if str(error) else type(error).__name__
    return SectionStatus(name=name, status="Failed", error=message[:MAX_TEXT_LENGTH])


def _arrange[T: Item](
    name: SectionName, items: Sequence[T], limit: int
) -> tuple[tuple[T, ...], SectionStatus]:
    """Sort the items of a section and cap their number."""
    ordered = sorted(items, key=lambda item: item.sort_key)
    # Two identical events are two real events. Any other repeated key is an
    # error of the adapter.
    if name != "events" and len({item.sort_key for item in ordered}) != len(ordered):
        msg = "the source returned duplicate items"
        raise ValueError(msg)
    omitted = max(len(ordered) - limit, 0)
    if omitted == 0:
        return tuple(ordered), SectionStatus(name=name, status="Complete")
    # Events are sorted by time, and the most recent ones are kept.
    kept = ordered[-limit:] if name == "events" else ordered[:limit]
    return tuple(kept), SectionStatus(name=name, status="Truncated", omitted=omitted)


async def collect(
    period: Period,
    kubernetes: KubernetesSource,
    metrics: MetricsSource,
    *,
    timeout_seconds: float = COLLECTION_TIMEOUT_SECONDS,
    now: Callable[[], datetime] = _utc_now,
) -> Snapshot:
    """Run every collector and return the raw snapshot.

    Collectors run concurrently. One that raises, or that is still running when
    the timeout expires, leaves its section empty and marked as failed, and
    does not affect the others.
    """

    async def items[T: Item](
        name: SectionName, source: Awaitable[Sequence[T]], limit: int
    ) -> tuple[tuple[T, ...], SectionStatus]:
        try:
            async with asyncio.timeout(timeout_seconds):
                return _arrange(name, await source, limit)
        except Exception as error:
            return (), _failed(name, error)

    async def cluster_info() -> tuple[Cluster | None, SectionStatus]:
        try:
            async with asyncio.timeout(timeout_seconds):
                info = await kubernetes.cluster()
        except Exception as error:
            return None, _failed("cluster", error)
        return info, SectionStatus(name="cluster", status="Complete")

    async with asyncio.TaskGroup() as group:
        cluster = group.create_task(cluster_info())
        nodes = group.create_task(items("nodes", kubernetes.nodes(), MAX_NODES))
        workloads = group.create_task(items("workloads", kubernetes.workloads(), MAX_WORKLOADS))
        pods = group.create_task(items("pods", kubernetes.pods(), MAX_PODS))
        storage = group.create_task(items("storage", kubernetes.storage(), MAX_CLAIMS))
        events = group.create_task(items("events", kubernetes.events(period), MAX_EVENTS))
        usage = group.create_task(items("usage", metrics.usage(period), MAX_NODES))

    return Snapshot(
        period=period,
        collected_at=now(),
        cluster=cluster.result()[0],
        nodes=nodes.result()[0],
        workloads=workloads.result()[0],
        pods=pods.result()[0],
        storage=storage.result()[0],
        events=events.result()[0],
        usage=usage.result()[0],
        sections=(
            cluster.result()[1],
            nodes.result()[1],
            workloads.result()[1],
            pods.result()[1],
            storage.result()[1],
            events.result()[1],
            usage.result()[1],
        ),
    )
