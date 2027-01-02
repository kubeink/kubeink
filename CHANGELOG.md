# Changelog

## 0.1.0 (2027-01-02)


### Features

* add the ReportProfile and ClusterReport APIs ([#44](https://github.com/kubeink/kubeink/issues/44)) ([84474f6](https://github.com/kubeink/kubeink/commit/84474f61249cc28f949a97daaf4bac1f82f5119f))
* add the snapshot and alias mapping models ([#58](https://github.com/kubeink/kubeink/issues/58)) ([2e485bb](https://github.com/kubeink/kubeink/commit/2e485bb5244cd96da61a775e94bd1121f8dc7674))
* add the source ports and the collection step ([#60](https://github.com/kubeink/kubeink/issues/60)) ([f571421](https://github.com/kubeink/kubeink/commit/f57142196a10c08c15adf9d7a4134ffdfe20b8ba))
* align report roles with the contract and add the agents identity ([#52](https://github.com/kubeink/kubeink/issues/52)) ([2b0aea9](https://github.com/kubeink/kubeink/commit/2b0aea988ee55d1ff693e6dedab23b93c94d8af1))
* create a ClusterReport at each scheduled time ([#50](https://github.com/kubeink/kubeink/issues/50)) ([57b7a98](https://github.com/kubeink/kubeink/commit/57b7a98e58c1dce59586643c7861d7f465b4c084))
* expose Prometheus metrics for report creation and pruning ([#54](https://github.com/kubeink/kubeink/issues/54)) ([d60f6b0](https://github.com/kubeink/kubeink/commit/d60f6b00a137f03efafccb0701bf08db5c5e96a4))
* generate the JSON Schemas of the snapshot and the mapping ([#59](https://github.com/kubeink/kubeink/issues/59)) ([f98c096](https://github.com/kubeink/kubeink/commit/f98c096345d0e92ff3c3a6d872999da9e4bd3f94))
* prune report history and record events for ReportProfiles ([#51](https://github.com/kubeink/kubeink/issues/51)) ([bb6bc9b](https://github.com/kubeink/kubeink/commit/bb6bc9b60a70d32d533ce11d6ee88df084a5b38a))
* validate and schedule ReportProfiles in the controller ([#48](https://github.com/kubeink/kubeink/issues/48)) ([62b642d](https://github.com/kubeink/kubeink/commit/62b642df52c86436c2975a2258daabaf431c6dd3))


### Bug Fixes

* **deps:** update github.com/google/cel-go to v0.30.0 ([#41](https://github.com/kubeink/kubeink/issues/41)) ([34a2ade](https://github.com/kubeink/kubeink/commit/34a2ade47ae46315b5cd54548c1448c48258e1f1))
* **deps:** update golang.org/x/net to v0.65.0 ([#34](https://github.com/kubeink/kubeink/issues/34)) ([35f3f37](https://github.com/kubeink/kubeink/commit/35f3f371425e6525143fec58f69788fd6039ae83))
* **deps:** update modules with known vulnerabilities ([#9](https://github.com/kubeink/kubeink/issues/9)) ([0079627](https://github.com/kubeink/kubeink/commit/007962711f9291985c4cc6e0d1afdea1316bdbdd))
* **deps:** update OpenTelemetry Go to v1.48.0 ([#49](https://github.com/kubeink/kubeink/issues/49)) ([4069ecc](https://github.com/kubeink/kubeink/commit/4069ecceef47049dd6ef74c4d6b5dd152019e478))
