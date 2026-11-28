# 0009. No user interface until 1.0

- **Status:** Accepted
- **Date:** 2026-11-28

## Context

A web interface would make reports easier to browse, but it is a whole
application to build, secure and maintain. Before 1.0 the API will still
change, and every change would have to be followed by the interface too.

## Decision

kubeink has no user interface of its own before 1.0. Reports are managed
through the custom resources, the CLI and the rendered report files. After
1.0, the interface will be a dynamic plugin for the OpenShift console, which
reads the same resources.

## Consequences

Effort goes into the controller, the agents and the API while they are still
changing. Users who prefer a graphical interface will have to wait for 1.0,
and the console plugin will only cover OpenShift at first.
