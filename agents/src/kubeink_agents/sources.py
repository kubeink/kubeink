"""Ports to the sources of cluster data.

Adapters return validated items in any order and raise on failure. Sorting,
limits and failures are handled by the collection step, once for all adapters.
"""

from collections.abc import Sequence
from typing import Protocol

from kubeink_agents.snapshot import (
    Claim,
    Cluster,
    Event,
    Node,
    NodeUsage,
    Period,
    Pod,
    Workload,
)


class KubernetesSource(Protocol):
    """Reads the state of the cluster from the Kubernetes API."""

    async def cluster(self) -> Cluster: ...

    async def nodes(self) -> Sequence[Node]: ...

    async def workloads(self) -> Sequence[Workload]: ...

    async def pods(self) -> Sequence[Pod]: ...

    async def storage(self) -> Sequence[Claim]: ...

    async def events(self, period: Period) -> Sequence[Event]: ...


class MetricsSource(Protocol):
    """Reads resource usage over a period from Prometheus."""

    async def usage(self, period: Period) -> Sequence[NodeUsage]: ...
