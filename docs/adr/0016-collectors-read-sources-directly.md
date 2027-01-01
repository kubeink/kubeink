# 0016. Collectors read their sources directly

- **Status:** Accepted
- **Date:** 2027-01-01

## Context

The collectors gather the data of every report from the Kubernetes API and
Prometheus. They are deterministic (ADR 0003): the profile defines what they
read, and the same cluster state always gives the same data. The first version
of the architecture placed read-only MCP servers between the collectors and
their sources. MCP is a protocol for models to discover and call tools, and no
model takes part in collection. The specialist agents of later phases do need
tools to look deeper into an area, and those tools must return the same data
as the report.

## Decision

Collectors are adapters behind data source ports (ADR 0006). They read the
Kubernetes API and Prometheus directly, with their standard clients and
read-only credentials, and return data validated with Pydantic models. The
read-only MCP servers that the agents use as tools are built on the same
adapters, so the data an agent sees has the same shape, the same limits and
the same pseudonymisation as the data in the report.

## Consequences

Collection has fewer moving parts and less latency, and its tests need only
fake adapters or a kind cluster, with no MCP server. The MCP servers arrive
with the agents that use them, without data access code of their own. The
trade-off is that the adapters have two consumers, the collectors and the MCP
servers, so their interfaces must stay small and stable.
