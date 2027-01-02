import asyncio
from collections.abc import Sequence
from dataclasses import dataclass
from datetime import UTC, datetime, timedelta

import pytest

from kubeink_agents import collect as collect_module
from kubeink_agents.base import MAX_TEXT_LENGTH
from kubeink_agents.collect import collect
from kubeink_agents.snapshot import (
    SECTION_NAMES,
    Claim,
    Cluster,
    Event,
    Node,
    NodeUsage,
    ObjectRef,
    Period,
    Pod,
    Resources,
    SectionStatus,
    Snapshot,
    Workload,
)

START = datetime(2026, 12, 1, 5, 0, tzinfo=UTC)
END = datetime(2027, 1, 1, 5, 0, tzinfo=UTC)
PERIOD = Period(start=START, end=END)
COLLECTED_AT = END + timedelta(minutes=1)
CLUSTER = Cluster(kubernetes_version="v1.37.0", platform="kubernetes")


def node(name: str) -> Node:
    resources = Resources(cpu=4000, memory=16 * 2**30, pods=110)
    return Node(
        name=name,
        roles=("worker",),
        ready=True,
        pressure=(),
        kubelet_version="v1.37.0",
        capacity=resources,
        allocatable=resources,
        unschedulable=False,
    )


def workload(name: str) -> Workload:
    return Workload(
        kind="Deployment",
        namespace="shop",
        name=name,
        desired=1,
        ready=1,
        available=1,
        images=(),
    )


def pod(name: str) -> Pod:
    return Pod(namespace="shop", name=name, phase="Pending", restarts=0)


def claim(name: str) -> Claim:
    return Claim(namespace="shop", name=name, phase="Pending", requested=2**30)


def event(day: int, count: int = 1) -> Event:
    return Event(
        namespace="shop",
        regarding=ObjectRef(kind="Pod", namespace="shop", name="web-1"),
        reason="BackOff",
        note="Back-off restarting failed container",
        count=count,
        last_seen=START + timedelta(days=day),
    )


def node_usage(name: str) -> NodeUsage:
    return NodeUsage(node=name, cpu_average=0.3, cpu_max=0.9, memory_average=0.5, memory_max=0.7)


@dataclass
class FakeKubernetes:
    """Returns fixed items. nodes_error and nodes_delay make one section fail."""

    nodes_items: Sequence[Node] = ()
    workloads_items: Sequence[Workload] = ()
    pods_items: Sequence[Pod] = ()
    storage_items: Sequence[Claim] = ()
    events_items: Sequence[Event] = ()
    cluster_error: Exception | None = None
    nodes_error: Exception | None = None
    nodes_delay: float = 0
    events_period: Period | None = None

    async def cluster(self) -> Cluster:
        if self.cluster_error is not None:
            raise self.cluster_error
        return CLUSTER

    async def nodes(self) -> Sequence[Node]:
        await asyncio.sleep(self.nodes_delay)
        if self.nodes_error is not None:
            raise self.nodes_error
        return self.nodes_items

    async def workloads(self) -> Sequence[Workload]:
        return self.workloads_items

    async def pods(self) -> Sequence[Pod]:
        return self.pods_items

    async def storage(self) -> Sequence[Claim]:
        return self.storage_items

    async def events(self, period: Period) -> Sequence[Event]:
        self.events_period = period
        return self.events_items


@dataclass
class FakeMetrics:
    usage_items: Sequence[NodeUsage] = ()
    usage_period: Period | None = None

    async def usage(self, period: Period) -> Sequence[NodeUsage]:
        self.usage_period = period
        return self.usage_items


def run(
    kubernetes: FakeKubernetes | None = None,
    metrics: FakeMetrics | None = None,
    timeout_seconds: float = 5,
) -> Snapshot:
    return asyncio.run(
        collect(
            PERIOD,
            kubernetes or FakeKubernetes(),
            metrics or FakeMetrics(),
            timeout_seconds=timeout_seconds,
            now=lambda: COLLECTED_AT,
        )
    )


def status(snapshot: Snapshot, name: str) -> SectionStatus:
    return next(section for section in snapshot.sections if section.name == name)


def test_collects_and_sorts_every_section() -> None:
    kubernetes = FakeKubernetes(
        nodes_items=[node("b"), node("a")],
        workloads_items=[workload("b"), workload("a")],
        pods_items=[pod("b"), pod("a")],
        storage_items=[claim("b"), claim("a")],
        events_items=[event(2), event(1)],
    )
    metrics = FakeMetrics(usage_items=[node_usage("b"), node_usage("a")])

    snapshot = run(kubernetes, metrics)

    assert snapshot == Snapshot(
        period=PERIOD,
        collected_at=COLLECTED_AT,
        cluster=CLUSTER,
        nodes=(node("a"), node("b")),
        workloads=(workload("a"), workload("b")),
        pods=(pod("a"), pod("b")),
        storage=(claim("a"), claim("b")),
        events=(event(1), event(2)),
        usage=(node_usage("a"), node_usage("b")),
        sections=tuple(SectionStatus(name=name, status="Complete") for name in SECTION_NAMES),
    )


def test_passes_the_period_to_the_sources() -> None:
    kubernetes, metrics = FakeKubernetes(), FakeMetrics()

    run(kubernetes, metrics)

    assert kubernetes.events_period == PERIOD
    assert metrics.usage_period == PERIOD


def test_a_failed_section_does_not_affect_the_others() -> None:
    kubernetes = FakeKubernetes(
        nodes_items=[node("a")],
        pods_items=[pod("a")],
        nodes_error=ConnectionError("connection refused"),
    )

    snapshot = run(kubernetes)

    assert snapshot.nodes == ()
    assert status(snapshot, "nodes") == SectionStatus(
        name="nodes", status="Failed", error="ConnectionError: connection refused"
    )
    assert snapshot.pods == (pod("a"),)
    assert status(snapshot, "pods").status == "Complete"


def test_the_cluster_section_can_fail() -> None:
    snapshot = run(FakeKubernetes(cluster_error=PermissionError("forbidden")))

    assert snapshot.cluster is None
    assert status(snapshot, "cluster").error == "PermissionError: forbidden"


def test_a_slow_section_fails_when_the_timeout_expires() -> None:
    kubernetes = FakeKubernetes(pods_items=[pod("a")], nodes_delay=60)

    snapshot = run(kubernetes, timeout_seconds=0.05)

    assert status(snapshot, "nodes").error == "TimeoutError"
    assert snapshot.pods == (pod("a"),)


def test_long_errors_are_capped() -> None:
    snapshot = run(FakeKubernetes(nodes_error=RuntimeError("x" * 5000)))

    error = status(snapshot, "nodes").error
    assert error is not None
    assert len(error) == MAX_TEXT_LENGTH


def test_duplicate_items_fail_their_section() -> None:
    snapshot = run(FakeKubernetes(pods_items=[pod("a"), pod("a")]))

    assert snapshot.pods == ()
    assert status(snapshot, "pods").error == "ValueError: the source returned duplicate items"


def test_identical_events_are_kept() -> None:
    snapshot = run(FakeKubernetes(events_items=[event(1), event(1)]))

    assert snapshot.events == (event(1), event(1))


def test_the_order_of_the_source_does_not_matter() -> None:
    events = [event(1, count=2), event(1, count=1)]

    assert run(FakeKubernetes(events_items=events)) == run(
        FakeKubernetes(events_items=events[::-1])
    )


def test_a_section_over_its_limit_keeps_the_first_items(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(collect_module, "MAX_PODS", 2)

    snapshot = run(FakeKubernetes(pods_items=[pod("c"), pod("b"), pod("a")]))

    assert snapshot.pods == (pod("a"), pod("b"))
    assert status(snapshot, "pods") == SectionStatus(name="pods", status="Truncated", omitted=1)


def test_events_over_the_limit_keep_the_most_recent(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(collect_module, "MAX_EVENTS", 2)

    snapshot = run(FakeKubernetes(events_items=[event(3), event(1), event(2)]))

    assert snapshot.events == (event(2), event(3))
    assert status(snapshot, "events").omitted == 1


def test_collected_at_defaults_to_the_current_time() -> None:
    before = datetime.now(UTC)

    snapshot = asyncio.run(collect(PERIOD, FakeKubernetes(), FakeMetrics()))

    assert before <= snapshot.collected_at <= datetime.now(UTC)
