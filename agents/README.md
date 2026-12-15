# kubeink-agents

The multi-agent service of kubeink. It watches `ClusterReport` resources,
runs the collectors, pseudonymises the data, coordinates the agents that
interpret it and writes the rendered report back to the resource status.

See the [main README](../README.md) for an overview of the project.
