# Project Roadmap

Last updated: 2026-01-04

---

## Phase 1: Modernization [ACTIVE]

**Goal:** Stabilize codebase, upgrade all dependencies, achieve comprehensive test coverage, and establish quality gates before any new features.

**Completion Criteria:** All topics COMPLETED, all tests passing, Go 1.21+, modern dependencies, no technical debt.

### Topics

#### fix-failing-tests [COMPLETED]
- **Description:** Fix TestBuildDockerImage failure (socket files in tar archive)
- **Epic:** None
- **Priority:** Critical
- **Completed:** 2026-01-03
- **Commit:** 8652152
- **Acceptance Criteria:**
  - ✅ All existing tests pass (15/15)
  - ✅ No skipped tests
  - ✅ CI pipeline green (pending push)

#### upgrade-go-version [COMPLETED]
- **Description:** Upgrade from Go 1.13 to Go 1.23
- **Epic:** None
- **Priority:** Critical
- **Dependencies:** fix-failing-tests
- **Completed:** 2026-01-04
- **Commits:** e0a7c11 (Go 1.23), 614a74b (io/ioutil removal)
- **Acceptance Criteria:**
  - ✅ go.mod updated to Go 1.23
  - ✅ All code compiles without deprecation warnings
  - ✅ Deprecated io/ioutil replaced with io/os
  - ⏳ Using modern Go features (slog, etc.) - tracked in add-structured-logging

#### upgrade-docker-sdk [COMPLETED]
- **Description:** Upgrade Docker SDK from v1.13.1 (2017) to v27.4.1
- **Epic:** None
- **Priority:** Critical
- **Dependencies:** upgrade-go-version
- **Completed:** 2026-01-04
- **Commit:** (uncommitted - ready for commit)
- **Acceptance Criteria:**
  - ✅ Docker SDK updated to v27.4.1 (latest stable)
  - ✅ All API calls updated for new SDK (types moved to subpackages)
  - ✅ All tests pass with new SDK (15/15)
  - ✅ Client wrapper added to handle new ContainerCreate signature
- **Changes Made:**
  - go.mod: docker/docker v1.13.1 → v27.4.1+incompatible
  - go.mod: Removed replace directive for docker/engine
  - types.go: Updated APIclient interface with new type signatures
  - container.go: Updated to use container.* types
  - image.go: Updated to use image.PullOptions, types.ImageBuildOptions
  - network.go: Updated to use network.* types
  - volume.go: Updated to use volume.* types
  - cli/cli.go: Added dockerClientWrapper adapter

#### upgrade-dependencies [COMPLETED]
- **Description:** Update all other dependencies to current versions
- **Epic:** None
- **Priority:** High
- **Dependencies:** upgrade-docker-sdk
- **Completed:** 2026-01-04
- **Commit:** (part of Docker SDK upgrade)
- **Acceptance Criteria:**
  - ✅ yaml.v3 updated to v3.0.1 (stable)
  - ✅ golang.org/x/sync updated to v0.10.0
  - ✅ All indirect dependencies updated
  - ⏳ No known vulnerabilities (govulncheck clean) - needs verification
- **Dependencies Updated:**
  - github.com/docker/docker-credential-helpers v0.6.3 → v0.8.2
  - github.com/docker/go-connections v0.4.0 → v0.5.0
  - github.com/pkg/errors v0.8.1 → v0.9.1
  - golang.org/x/sync v0.0.0-... → v0.10.0
  - gopkg.in/yaml.v3 v3.0.0-... → v3.0.1
  - Many indirect deps modernized (opentelemetry, etc.)

#### fix-code-quality [PROPOSED]
- **Description:** Fix typos, magic numbers, and code smells
- **Epic:** None
- **Priority:** High
- **Dependencies:** upgrade-dependencies
- **Acceptance Criteria:**
  - Buildstruct renamed to BuildConfig
  - CurentDir renamed to CurrentDir
  - Magic rune numbers replaced with named constants
  - golangci-lint passes with strict config

#### add-structured-logging [PROPOSED]
- **Description:** Replace fmt.Println with structured logging (slog)
- **Epic:** None
- **Priority:** High
- **Dependencies:** upgrade-go-version
- **Acceptance Criteria:**
  - All fmt.Println calls replaced with slog
  - Log levels used appropriately (debug, info, warn, error)
  - Context included in log messages
  - -v/-q flags control verbosity

#### improve-test-coverage [PROPOSED]
- **Description:** Achieve comprehensive test coverage across all packages
- **Epic:** None
- **Priority:** High
- **Dependencies:** fix-failing-tests, upgrade-docker-sdk
- **Acceptance Criteria:**
  - Coverage >= 70% across all packages
  - CLI package has tests
  - Integration tests with real Docker
  - All edge cases covered

#### modernize-ci-pipeline [PROPOSED]
- **Description:** Update GitHub Actions to modern versions and add quality gates
- **Epic:** None
- **Priority:** Medium
- **Dependencies:** upgrade-go-version
- **Acceptance Criteria:**
  - ubuntu-latest instead of ubuntu-18.04
  - Go 1.21+ in CI matrix
  - golangci-lint added
  - govulncheck added
  - Coverage reports maintained

---

## Phase 2: Compose Spec Core Features [QUEUED]

**Goal:** Implement the most commonly used Compose Specification features.

**Blocked By:** Phase 1 must be COMPLETED first.

### Topics

#### depends-on [PROPOSED]
- **Description:** Implement service startup ordering with dependency resolution
- **Epic:** None
- **Priority:** Critical
- **Acceptance Criteria:**
  - Simple depends_on (list of service names)
  - Dependency graph with topological sort
  - Parallel start within dependency tiers
  - Conditions: service_started, service_healthy, service_completed_successfully

#### healthcheck [PROPOSED]
- **Description:** Implement container health check support
- **Epic:** None
- **Priority:** Critical
- **Dependencies:** depends-on
- **Acceptance Criteria:**
  - Health check configuration from compose file
  - Health polling loop
  - Integration with depends_on conditions

#### container-runtime-options [PROPOSED]
- **Description:** Implement user, working_dir, tty, entrypoint, init
- **Epic:** None
- **Priority:** High
- **Acceptance Criteria:**
  - user: "uid:gid" support
  - working_dir support
  - stdin_open and tty support
  - entrypoint override
  - init: true support

#### enhanced-networking [PROPOSED]
- **Description:** Implement custom networks, aliases, DNS config
- **Epic:** None
- **Priority:** High
- **Acceptance Criteria:**
  - Top-level networks: definition
  - Service-level network assignment with aliases
  - network_mode support
  - dns and dns_search config
  - extra_hosts support

#### enhanced-volumes [PROPOSED]
- **Description:** Implement read-only, tmpfs, long-form syntax
- **Epic:** None
- **Priority:** High
- **Acceptance Criteria:**
  - Read-only volumes (:ro)
  - SELinux labels (:Z, :z)
  - tmpfs mounts
  - Long-form volume syntax

---

## Phase 3: Compose Spec Extended Features [QUEUED]

**Goal:** Implement extended features for production use cases.

**Blocked By:** Phase 2 core features complete.

### Topics

#### variable-interpolation [PROPOSED]
- **Description:** Implement ${VAR:-default} style variable expansion
- **Epic:** None
- **Priority:** Medium

#### security-options [PROPOSED]
- **Description:** Implement cap_add, cap_drop, privileged, security_opt
- **Epic:** None
- **Priority:** Medium

#### resource-limits [PROPOSED]
- **Description:** Implement CPU/memory limits via deploy.resources
- **Epic:** None
- **Priority:** Medium

#### logging-config [PROPOSED]
- **Description:** Implement logging driver and options
- **Epic:** None
- **Priority:** Low

---

## Phase 4: Composition Features [QUEUED]

**Goal:** Advanced compose file composition and organization.

**Blocked By:** Phase 3 complete.

### Topics

#### profiles [PROPOSED]
- **Description:** Implement service profiles for selective startup
- **Epic:** None
- **Priority:** Low

#### include-directive [PROPOSED]
- **Description:** Implement include for compose file composition
- **Epic:** None
- **Priority:** Low

#### extends [PROPOSED]
- **Description:** Implement service extension from other files
- **Epic:** None
- **Priority:** Low

#### file-merging [PROPOSED]
- **Description:** Support multiple -f flags with proper merge behavior
- **Epic:** None
- **Priority:** Low
