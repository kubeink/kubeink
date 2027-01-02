import json
from datetime import UTC, datetime, timedelta, timezone

import pytest
from pydantic import ValidationError

from kubeink_agents.snapshot import (
    SECTION_NAMES,
    Claim,
    Cluster,
    Event,
    Image,
    Node,
    NodeUsage,
    ObjectRef,
    Period,
    Pod,
    Resources,
    SectionStatus,
    Snapshot,
    Workload,
    WorkloadRef,
)

START = datetime(2026, 12, 1, 5, 0, tzinfo=UTC)
END = datetime(2027, 1, 1, 5, 0, tzinfo=UTC)
REAL_NAME = "payments-prod"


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


def pod(namespace: str, name: str) -> Pod:
    return Pod(
        namespace=namespace,
        name=name,
        owner=WorkloadRef(kind="Deployment", name="web"),
        phase="Pending",
        reason="Unschedulable",
        restarts=0,
    )


def event(last_seen: datetime, note: str = "Back-off restarting failed container") -> Event:
    return Event(
        namespace="shop",
        regarding=ObjectRef(kind="Pod", namespace="shop", name="web-1"),
        reason="BackOff",
        note=note,
        count=3,
        last_seen=last_seen,
    )


def complete_sections() -> tuple[SectionStatus, ...]:
    return tuple(SectionStatus(name=name, status="Complete") for name in SECTION_NAMES)


def snapshot(**fields: object) -> Snapshot:
    values: dict[str, object] = {
        "period": Period(start=START, end=END),
        "collected_at": END + timedelta(minutes=1),
        "sections": complete_sections(),
    }
    values.update(fields)
    return Snapshot.model_validate(values)


def full_snapshot() -> Snapshot:
    return snapshot(
        cluster=Cluster(kubernetes_version="v1.37.0", platform="kubernetes"),
        nodes=(node("worker-a"), node("worker-b")),
        workloads=(
            Workload(
                kind="Deployment",
                namespace="shop",
                name="web",
                desired=3,
                ready=2,
                available=2,
                images=(
                    Image(
                        registry="registry.example.internal:5000",
                        repository="shop/web",
                        tag="1.4.2",
                        digest="sha256:" + "a" * 64,
                    ),
                ),
            ),
        ),
        pods=(pod("shop", "web-1"),),
        storage=(
            Claim(
                namespace="shop",
                name="data",
                storage_class="standard",
                phase="Bound",
                requested=10 * 2**30,
                capacity=10 * 2**30,
            ),
        ),
        events=(event(START + timedelta(days=1)),),
        usage=(
            NodeUsage(
                node="worker-a",
                cpu_average=0.35,
                cpu_max=0.9,
                memory_average=0.5,
                memory_max=0.75,
            ),
        ),
    )


def test_snapshot_round_trips_through_json() -> None:
    original = full_snapshot()

    restored = Snapshot.model_validate_json(original.model_dump_json())

    assert restored == original


def test_json_uses_camel_case() -> None:
    data = json.loads(full_snapshot().model_dump_json())

    assert data["schemaVersion"] == "v1alpha1"
    assert "collectedAt" in data
    assert "kubeletVersion" in data["nodes"][0]
    assert "lastSeen" in data["events"][0]


def test_period_end_must_be_after_start() -> None:
    with pytest.raises(ValidationError, match="end must be after start"):
        Period(start=END, end=START)


def test_times_must_be_utc() -> None:
    madrid = timezone(timedelta(hours=1))

    with pytest.raises(ValidationError, match="must be in UTC"):
        Period(start=START.astimezone(madrid), end=END)


def test_times_must_have_a_time_zone() -> None:
    with pytest.raises(ValidationError, match="timezone"):
        Period(start=START.replace(tzinfo=None), end=END)


def test_unknown_fields_are_rejected() -> None:
    with pytest.raises(ValidationError, match="Extra inputs are not permitted"):
        Cluster.model_validate(
            {"kubernetesVersion": "v1.37.0", "platform": "kubernetes", "labels": {}}
        )


def test_models_are_frozen() -> None:
    cluster = Cluster(kubernetes_version="v1.37.0", platform="kubernetes")

    with pytest.raises(ValidationError, match="frozen"):
        cluster.platform = "openshift"  # type: ignore[misc]


def test_sections_must_be_listed_in_order() -> None:
    with pytest.raises(ValidationError, match="sections must list"):
        snapshot(sections=complete_sections()[::-1])


def test_failed_section_must_be_empty() -> None:
    sections = tuple(
        SectionStatus(name=name, status="Failed", error="timeout")
        if name == "nodes"
        else SectionStatus(name=name, status="Complete")
        for name in SECTION_NAMES
    )

    with pytest.raises(ValidationError, match="section nodes failed"):
        snapshot(nodes=(node("worker-a"),), sections=sections)


def test_failed_and_truncated_sections_are_accepted() -> None:
    statuses = {
        "cluster": SectionStatus(name="cluster", status="Failed", error="connection refused"),
        "events": SectionStatus(name="events", status="Truncated", omitted=250),
    }
    sections = tuple(
        statuses.get(name, SectionStatus(name=name, status="Complete")) for name in SECTION_NAMES
    )

    result = snapshot(sections=sections, events=(event(START),))

    assert result.cluster is None
    assert result.sections == sections


@pytest.mark.parametrize(
    ("status", "omitted", "error"),
    [
        ("Complete", 5, None),
        ("Truncated", 0, None),
        ("Complete", 0, "timeout"),
        ("Failed", 0, None),
    ],
)
def test_section_fields_must_match_status(status: str, omitted: int, error: str | None) -> None:
    with pytest.raises(ValidationError, match="exactly when the status is"):
        SectionStatus.model_validate(
            {"name": "events", "status": status, "omitted": omitted, "error": error}
        )


def test_nodes_must_be_sorted() -> None:
    with pytest.raises(ValidationError, match="nodes must be sorted"):
        snapshot(nodes=(node("worker-b"), node("worker-a")))


def test_pods_must_not_repeat() -> None:
    with pytest.raises(ValidationError, match="pods must be sorted, without duplicates"):
        snapshot(pods=(pod("shop", "web-1"), pod("shop", "web-1")))


def test_events_must_be_sorted() -> None:
    later = START + timedelta(days=2)

    with pytest.raises(ValidationError, match="events must be sorted"):
        snapshot(events=(event(later), event(START)))


def test_identical_events_are_allowed() -> None:
    same = event(START)

    assert snapshot(events=(same, same)).events == (same, same)


def test_image_digest_must_be_sha256() -> None:
    with pytest.raises(ValidationError, match="should match pattern"):
        Image(registry="docker.io", repository="library/nginx", digest="md5:abc")


def test_errors_do_not_include_the_input() -> None:
    with pytest.raises(ValidationError) as caught:
        Pod(namespace=REAL_NAME * 20, name="web-1", phase="Pending", restarts=0)

    assert REAL_NAME not in str(caught.value)
