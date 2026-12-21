Change log
================================================

All notable changes to the LaunchDarkly Relay Proxy Helm Chart will be documented in this file. This project adheres to [Semantic Versioning](https://semver.org).


## [4.0.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.11.4...4.0.0) (2026-12-21)


### ⚠ BREAKING CHANGES

* Use fixed pod volume names so they fit the 63-character label limit ([#174](https://github.com/launchdarkly/ld-relay-helm/issues/174))
* Don't mount the service account token and default to a read-only root filesystem ([#171](https://github.com/launchdarkly/ld-relay-helm/issues/171))
* Require Kubernetes 1.32 or later ([#170](https://github.com/launchdarkly/ld-relay-helm/issues/170))
* Run the Relay Proxy as uid 65532 instead of uid 1000
* Make pods ready only after every environment initializes, using the /status expect checks
* Remove the deprecated pod.distruptionBudget value
* Install Relay Proxy v9, which uses a distroless image with no shell ([#165](https://github.com/launchdarkly/ld-relay-helm/issues/165))
* Default the security context to the fields the restricted Pod Security Standard requires ([#155](https://github.com/launchdarkly/ld-relay-helm/issues/155))

### Features

* Default the security context to the fields the restricted Pod Security Standard requires ([#155](https://github.com/launchdarkly/ld-relay-helm/issues/155)) ([d5799e1](https://github.com/launchdarkly/ld-relay-helm/commit/d5799e18fbe41ed2cccbfda3ee10747b840b4ac6))
* Don't mount the service account token and default to a read-only root filesystem ([#171](https://github.com/launchdarkly/ld-relay-helm/issues/171)) ([77a3ab6](https://github.com/launchdarkly/ld-relay-helm/commit/77a3ab60a37fba0bee64f937d7e9ecd7a6d609fa))
* Install Relay Proxy v9, which uses a distroless image with no shell ([#165](https://github.com/launchdarkly/ld-relay-helm/issues/165)) ([cbc3a41](https://github.com/launchdarkly/ld-relay-helm/commit/cbc3a41d1c7e32979997fbec308fd819d8a1fc39))
* Make pods ready only after every environment initializes, using the /status expect checks ([cbc3a41](https://github.com/launchdarkly/ld-relay-helm/commit/cbc3a41d1c7e32979997fbec308fd819d8a1fc39))
* Remove the deprecated pod.distruptionBudget value ([cbc3a41](https://github.com/launchdarkly/ld-relay-helm/commit/cbc3a41d1c7e32979997fbec308fd819d8a1fc39))
* Render template expressions in secret references, env vars, and extra volumes ([#175](https://github.com/launchdarkly/ld-relay-helm/issues/175)) ([2729b6e](https://github.com/launchdarkly/ld-relay-helm/commit/2729b6efa2064e0c50c25327dd6309c1cadfbe6d))
* Require Kubernetes 1.32 or later ([#170](https://github.com/launchdarkly/ld-relay-helm/issues/170)) ([a7e934e](https://github.com/launchdarkly/ld-relay-helm/commit/a7e934e2146964b59f4e2622d0779aa20437f3f6))
* Run the Relay Proxy as uid 65532 instead of uid 1000 ([cbc3a41](https://github.com/launchdarkly/ld-relay-helm/commit/cbc3a41d1c7e32979997fbec308fd819d8a1fc39))


### Bug Fixes

* Bump default relay proxy version from 9.0.1 to 9.1.0 ([#166](https://github.com/launchdarkly/ld-relay-helm/issues/166)) ([f84a3d5](https://github.com/launchdarkly/ld-relay-helm/commit/f84a3d5ce9103490626fd01f06f382e8aeb3ee13))
* Bump default relay proxy version from 9.1.0 to 9.2.0 ([#176](https://github.com/launchdarkly/ld-relay-helm/issues/176)) ([39e9fa7](https://github.com/launchdarkly/ld-relay-helm/commit/39e9fa726fe64d6e6045738ce38bc58cb240b7a4))
* Bump default relay proxy version from 9.2.0 to 9.3.1 ([#178](https://github.com/launchdarkly/ld-relay-helm/issues/178)) ([a6cefef](https://github.com/launchdarkly/ld-relay-helm/commit/a6cefef70d9efa27d1e5531bb806aed317ffcccf))
* Use fixed pod volume names so they fit the 63-character label limit ([#174](https://github.com/launchdarkly/ld-relay-helm/issues/174)) ([230c67b](https://github.com/launchdarkly/ld-relay-helm/commit/230c67b1434b05f20645bd938e372d5e717c2094))

## [3.11.4](https://github.com/launchdarkly/ld-relay-helm/compare/3.11.3...3.11.4) (2026-11-19)


### Bug Fixes

* Bump default relay proxy version from 8.23.2 to 8.23.3 ([#156](https://github.com/launchdarkly/ld-relay-helm/issues/156)) ([bda8a41](https://github.com/launchdarkly/ld-relay-helm/commit/bda8a4140192282748f8e7d40a7d7b6abd6285be))
* Bump default relay proxy version from 8.23.3 to 8.23.4 ([#158](https://github.com/launchdarkly/ld-relay-helm/issues/158)) ([194827a](https://github.com/launchdarkly/ld-relay-helm/commit/194827ac3a58814b1f4233d3fcc7f5ce7abb0bb9))

## [3.11.3](https://github.com/launchdarkly/ld-relay-helm/compare/3.11.2...3.11.3) (2026-10-20)


### Bug Fixes

* Bump default relay proxy version from 8.23.1 to 8.23.2 ([#154](https://github.com/launchdarkly/ld-relay-helm/issues/154)) ([3f9011c](https://github.com/launchdarkly/ld-relay-helm/commit/3f9011cff8e0948b50d3e46733ba79c3876802f1))

## [3.11.2](https://github.com/launchdarkly/ld-relay-helm/compare/3.11.1...3.11.2) (2026-09-21)


### Bug Fixes

* Bump default relay proxy version from 8.21.0 to 8.22.0 ([#148](https://github.com/launchdarkly/ld-relay-helm/issues/148)) ([56ea574](https://github.com/launchdarkly/ld-relay-helm/commit/56ea574bb1faae4d44841219677b894d087dbb57))

## [3.11.1](https://github.com/launchdarkly/ld-relay-helm/compare/3.11.0...3.11.1) (2026-09-14)


### Bug Fixes

* hash only the config data in the checksum/config annotation ([#146](https://github.com/launchdarkly/ld-relay-helm/issues/146)) ([e341c29](https://github.com/launchdarkly/ld-relay-helm/commit/e341c2991d3e229689fbffb75c2850f7aa6f7bdf))

## [3.11.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.10.1...3.11.0) (2026-09-08)


### Features

* allow additional HPA metrics via autoscaling.additionalMetrics ([#143](https://github.com/launchdarkly/ld-relay-helm/issues/143)) ([ba05727](https://github.com/launchdarkly/ld-relay-helm/commit/ba0572711d584ee38bf1c6bdfb7efa5cfc033d8d))


### Bug Fixes

* Render the default CPU metric explicitly when no HPA metrics are set ([#145](https://github.com/launchdarkly/ld-relay-helm/issues/145)) ([62f0a91](https://github.com/launchdarkly/ld-relay-helm/commit/62f0a912dc75c4454d8c4ca24eaf525fae228598))

## [3.10.1](https://github.com/launchdarkly/ld-relay-helm/compare/3.10.0...3.10.1) (2026-08-27)


### Bug Fixes

* Bump default relay proxy version from 8.19.1 to 8.21.0 ([#139](https://github.com/launchdarkly/ld-relay-helm/issues/139)) ([348e242](https://github.com/launchdarkly/ld-relay-helm/commit/348e242ce3c20616c8d6e34c044d8629e6d2e4d9))

## [3.10.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.9.0...3.10.0) (2026-07-20)


### Features

* Add support for HTTP routing ([#132](https://github.com/launchdarkly/ld-relay-helm/issues/132)) ([5c79d98](https://github.com/launchdarkly/ld-relay-helm/commit/5c79d9885941a4732482f536b8ebd8a6770b81c7))

## [3.9.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.8.0...3.9.0) (2026-06-29)


### Features

* expose revisionHistoryLimit and dnsConfig/dnsPolicy as configurable values ([#125](https://github.com/launchdarkly/ld-relay-helm/issues/125)) ([c92136f](https://github.com/launchdarkly/ld-relay-helm/commit/c92136f2c59668295cfc6c2e1c2706e5bbe1cf58))

## [3.8.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.7.0...3.8.0) (2026-06-10)


### Features

* expose deployment rolling update strategy and HPA scale behavior as configurable values ([#117](https://github.com/launchdarkly/ld-relay-helm/issues/117)) ([c3b2259](https://github.com/launchdarkly/ld-relay-helm/commit/c3b22590d9f6c9549c04c9d4128c8b214a30c5b1))

## [3.7.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.6.1...3.7.0) (2026-06-02)


### Features

* Add explicit namespace support ([#115](https://github.com/launchdarkly/ld-relay-helm/issues/115)) ([90f85fd](https://github.com/launchdarkly/ld-relay-helm/commit/90f85fdb2d4b16cb9d502a2ff19e1a5719a005a2))

## [3.6.1](https://github.com/launchdarkly/ld-relay-helm/compare/3.6.0...3.6.1) (2026-05-06)


### Bug Fixes

* Bump default relay proxy version from 8.10.5 to 8.19.1 ([#112](https://github.com/launchdarkly/ld-relay-helm/issues/112)) ([b0eecc9](https://github.com/launchdarkly/ld-relay-helm/commit/b0eecc921d6d6ca93950db50ac99564ac152a24b))

## [3.6.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.5.0...3.6.0) (2026-04-06)


### Features

* Add option to configure startup probes in ld-relay container ([#103](https://github.com/launchdarkly/ld-relay-helm/issues/103)) ([cdac3d5](https://github.com/launchdarkly/ld-relay-helm/commit/cdac3d5eb39657e46282c5ab1b7511ac590a7649))


### Bug Fixes

* Default relay.lifecycle to map instead of array ([#99](https://github.com/launchdarkly/ld-relay-helm/issues/99)) ([613e261](https://github.com/launchdarkly/ld-relay-helm/commit/613e261bc287cde3951dc82a6e1afa8a0f9575ce))

## [3.5.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.4.1...3.5.0) (2026-02-10)


### Features

* Add support for init containers and multiple volumes ([#90](https://github.com/launchdarkly/ld-relay-helm/issues/90)) ([c5cd4ff](https://github.com/launchdarkly/ld-relay-helm/commit/c5cd4ff999d3210d2a613ca7e21dc166773f4cce))

## [3.4.1](https://github.com/launchdarkly/ld-relay-helm/compare/3.4.0...3.4.1) (2026-01-30)


### Bug Fixes

* Use fullname for config resources ([#86](https://github.com/launchdarkly/ld-relay-helm/issues/86)) ([b71f668](https://github.com/launchdarkly/ld-relay-helm/commit/b71f6687e6868fde9dceeaff87d42b7a540bf334)), closes [#85](https://github.com/launchdarkly/ld-relay-helm/issues/85)

## [3.4.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.3.2...3.4.0) (2025-05-20)


### Features

* Add commonLabels property ([#77](https://github.com/launchdarkly/ld-relay-helm/issues/77)) ([fd3acfe](https://github.com/launchdarkly/ld-relay-helm/commit/fd3acfe7af1155488ca669f4c28713d7d4dc1302))

## [3.3.2](https://github.com/launchdarkly/ld-relay-helm/compare/3.3.1...3.3.2) (2025-05-05)


### Bug Fixes

* Correct typo for PodDisruptionBudget ([#75](https://github.com/launchdarkly/ld-relay-helm/issues/75)) ([3042465](https://github.com/launchdarkly/ld-relay-helm/commit/304246580a75e4cda0b5fdbbfb922b1d621a1204))

## [3.3.1](https://github.com/launchdarkly/ld-relay-helm/compare/3.3.0...3.3.1) (2025-01-16)


### Bug Fixes

* Bump default relay proxy version from 8.2.0 to 8.10.5 ([#69](https://github.com/launchdarkly/ld-relay-helm/issues/69)) ([fc4693b](https://github.com/launchdarkly/ld-relay-helm/commit/fc4693babd4db37ba36ffe41ebcea1a72a1f68f6))

## [3.3.0](https://github.com/launchdarkly/ld-relay-helm/compare/3.2.0...3.3.0) (2024-03-19)


### Features

* Add option to define terminationGracePeriodSeconds ([#60](https://github.com/launchdarkly/ld-relay-helm/issues/60)) ([f65b60b](https://github.com/launchdarkly/ld-relay-helm/commit/f65b60b0cc0f1f956e3a951042095583e85cd542))

## [3.2.0] - 2024-02-21
### Added:
- Add support for container lifecycle hooks. (Thanks, [Helinanu](https://github.com/launchdarkly/ld-relay-helm/pull/57)!)

## [3.1.0] - 2023-12-01
### Added:
- Support setting a pod's priority class name. (Thanks, [kh3dron](https://github.com/launchdarkly/ld-relay-helm/pull/53)!)

## [3.0.0] - 2023-10-25
### Changed:
- Updated the default relay image to v8.2.0. To learn more about the changes involved, read [the Relay Changelog](https://github.com/launchdarkly/ld-relay/blob/v8/CHANGELOG.md).

### Removed:
- Removed previously deprecated config option `podAnnotations`. Use `pod.annotations` instead.
- Removed previously deprecated config option `podSecurityContext`. Use `pod.securityContext` instead.

## [2.4.0] - 2023-07-20
### Added:
- Support TopologySpreadConstraint and PodDisruptionBudget. (Thanks, [pjaak](https://github.com/launchdarkly/ld-relay-helm/pull/47)!)

## [2.3.0] - 2023-07-04
### Added:
- Support Dynamic EnvFrom existing K8s Secrets. (Thanks, [LiamStorkey](https://github.com/launchdarkly/ld-relay-helm/pull/45)!)

## [2.2.2] - 2023-05-11
### Fixed:
- Liveness and readiness probes, by default use an HTTP scheme. This breaks once TLS is enabled in the relay. values file now updated to allow these schemes to be overridden.

## [2.2.1] - 2023-05-10
### Fixed:
- Fix name collision when setting multiple secret values as volume mounts.

### Removed:
- `relay.secrets.volumeName` is no longer used when mounting secrets as volumes as all secrets as mounted within a shared volume.

## [2.2.0] - 2023-04-27
### Added:
- Support setting environment variables directly on the container spec through `relay.environmentVariables`. This enables more complex variable definitions. (Thanks, [uristernik](https://github.com/launchdarkly/ld-relay-helm/pull/34)!)

## [2.1.0] - 2023-04-05
### Added:
- Add ability to set labels on pods through `pod.labels` value. (Thanks, [kovaxur](https://github.com/launchdarkly/ld-relay-helm/pull/30)!)

### Deprecated:
- `podAnnotations` and `podSecurityContext` values have been deprecated. Use `pod.annotations` and `pod.securityContext` instead.

## [2.0.0] - 2023-03-24
### Changed:
- Updated default Relay Proxy version to v7.2.1 to support [contexts](https://docs.launchdarkly.com/home/contexts).

## [1.2.1] - 2023-02-24
### Changed:
- (Tests) Bumped golang.org/x/text from 0.3.6 to 0.3.8
- (Tests) Bumped golang.org/x/net from 0.0.0-20210614182718-04defd469f4e to 0.7.0
- (Tests) Bumped golang.org/x/crypto from 0.0.0-20210513164829-c07d793c2f9a to 0.1.0

## [1.2.0] - 2023-01-25
### Changed:
- Updated HorizontalPodAutoscaler to be compatible with older versions of Kubernetes. (Thanks, [guifl](https://github.com/launchdarkly/ld-relay-helm/pull/21)!)

## [1.1.0] - 2022-11-16
### Added:
- Allow setting annotations on the created service.
- Add mechanism for mounting secrets as files.

## [1.0.1] - 2022-11-07
### Fixed:
- Restart running containers if the ConfigMap values change.

## [1.0.0] - 2022-10-14
### Added:
- Initial release of the LaunchDarkly Relay Proxy Helm Chart
