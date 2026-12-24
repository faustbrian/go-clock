# Changelog

All notable changes follow [Keep a Changelog](https://keepachangelog.com/) and
the module follows semantic versioning.

## Unreleased

### Added

- `MicrosecondPrecision` wraps a `Clock` and rounds `Now` down to a whole
  microsecond, so readings persisted to microsecond-precision storage such
  as PostgreSQL still equal the value the program kept on clocks that read
  nanoseconds.

### Changed

- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff. The repository no longer depends on
  go-library-tools; `.golib.yaml`, `modules.json`, `packages.json`, the
  Makefile, the cspell setup and the `.verification` evidence are removed.

## 1.2.1 - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.

## [Unreleased]

### Documentation

- Distinguish system and buffered manual timer semantics, and clarify manual
  advancement, partial results, release and callback cooperation requirements.
- Document observer concurrency, tag ownership and reset measurement origins,
  along with package entry points, interface obligations and diagnostic fields.

## [1.2.0] - 2026-10-01

### Changed

- Raise the minimum supported and tested Go toolchain to 1.27.0.

## [1.1.0] - 2026-09-09

### Added

- Add `manual.Clock.Close` as the immediate, synchronous, idempotent release
  API while retaining `Shutdown` as a deprecated exact delegation.
- Distinguish observed sleep deadline and non-cancellation failures with new
  `deadline` and `failed` outcomes while preserving exact returned errors.

### Fixed

- Report only real active-to-stopped ticker transitions as stopped across
  repeated and concurrent stops, and reactivate observation state after reset.
- Make a closed manual clock reject every new sleep before context and duration
  preconditions.

### Changed

- Adopt the checksum-verified `go-library-tools` v1.4.0 CLI and immutable W14
  workflow while retaining the schema-v2 cohesion contract and package behavior.
- Publish the module's ecosystem family, API, lifecycle, ownership,
  compatibility, documentation, and delivery metadata, and enforce the
  cohesion contract locally and in hosted CI.
- Adopt the versioned shared `golib` repository contract for local and hosted
  verification while retaining package-owned API and mutation evidence.

### Documentation

- Complete the stable-v1 package entry contract with exact Go support,
  package and construction maps, actionable support and private vulnerability
  routes, release-tag guidance, and complete reference navigation.
- Make the public manual-clock quick start handle every error and release its
  owned clock.

- Link ecosystem guidance to the immutable v1.4.0 documentation release.
- Replace archived monorepo and hardening terminology with package-owned
  documentation and reproducible verification guidance.

## [1.0.0] - 2026-08-26

### Changed

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Documentation

- Replace obsolete standalone-repository links and workflow claims with
  monorepo-canonical targets and current release guidance.
- Document the package's initial stable `v1.0.0` scope and security policy.

- Link the package README to package-owned documentation.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-clock` identity while preserving its documented API and behavior.
- Delegate local mutation checks to the canonical exact-100 repository runner
  instead of accepting package-local survivors and timeouts.

### Added

- Differential system lifecycle, persistence monotonic-loss, synctest timer,
  ticker, callback, and independent wall/monotonic audit coverage.
- Blocking repeated race stress plus cold and contended benchmark baselines.
- Complete drained, canceled, failed, completed, and released state tables.

### Fixed

- Use deterministic execution counts for default fuzz smoke campaigns to avoid
  reporting the fuzz harness deadline as a clock failure.
- Keep future manual time frozen during a running callback until code
  explicitly waits on a nested or concurrent advancement, preventing reset
  deadlines from depending on goroutine scheduling.

### v1.0.0 scope

The following initial scope is included in `v1.0.0`.

#### Added

- Narrow wall-time, elapsed-time, sleep, timer, ticker, and callback contracts.
- Standard-library-backed `System` behavior for Go 1.26.6.
- Immutable fixed and bounded concurrency-safe manual clocks.
- Deterministic advancement waiters, registration ordering, wall jumps,
  callback synchronization, panic containment, and shutdown.
- Bounded advancement waiters and immediate release of superseded schedules.
- `testing/synctest` composition helpers and bounded lifecycle observations.
- Race, fuzz, leak, mutation, benchmark, security, compatibility, and release
  automation.

[Unreleased]: https://github.com/faustbrian/go-clock/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/faustbrian/go-clock/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/faustbrian/go-clock/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/faustbrian/go-clock/releases/tag/v1.0.0
