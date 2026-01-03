# Meli Modernization & Compose Spec Implementation Plan

## Executive Summary

Modernize Meli from a Go 1.13 codebase with ~30% compose spec coverage to a contemporary Go application implementing the most commonly used features of the Compose Specification.

**Current State:**
- Go 1.13 with outdated dependencies (Docker client v1.13.1)
- ~1,600 lines of code, ~500 lines of tests (one failing)
- Supports: image, build, ports, environment, env_file, volumes, labels, command, restart, links
- Missing: depends_on, healthcheck, networks config, user, working_dir, tty, expose, etc.

**Target State:**
- Go 1.21+ with modern dependencies
- Comprehensive test suite (passing)
- ~80% coverage of commonly-used Compose Spec features

---

## Phase 1: Foundation Modernization

### 1.1 Fix Existing Test Failures

**Problem:** `TestBuildDockerImage` fails due to socket files in the build context being tarred.

**Solution:** Skip socket files in `walkFnClosure()` function.

**Files:** `image.go`

### 1.2 Upgrade Go Version & Dependencies

**Actions:**
- Upgrade to Go 1.21+
- Update Docker SDK to current version (github.com/docker/docker v24.x or v25.x)
- Update yaml.v3 to stable version
- Update golang.org/x/sync
- Remove deprecated/unused dependencies

**Files:** `go.mod`, `go.sum`

### 1.3 Fix Typos & Code Quality

**Actions:**
- Rename `Buildstruct` → `BuildConfig`
- Rename `CurentDir` → `CurrentDir`
- Replace magic rune numbers with named constants
- Add structured error types

**Files:** `types.go`, `container.go`, `format.go`

### 1.4 Add Structured Logging

**Actions:**
- Replace `fmt.Println` with structured logger (slog from Go 1.21)
- Add log levels (debug, info, warn, error)
- Include context in log messages

**Files:** All `.go` files

---

## Phase 2: Core Compose Spec Features (High Priority)

Based on real-world usage patterns, these are the most commonly used features.

### 2.1 Service Startup Order: `depends_on`

**Priority:** Critical - Used in 90%+ of multi-service compose files

**Implementation:**
```yaml
depends_on:
  - db                              # Simple (service_started)
depends_on:
  db:
    condition: service_started       # Explicit
  cache:
    condition: service_healthy       # Wait for health
  migrations:
    condition: service_completed_successfully  # One-shot
```

**Approach:**
1. Build dependency graph from service definitions
2. Topological sort for startup order
3. Parallel start within dependency tiers
4. Support conditions: `service_started`, `service_healthy`, `service_completed_successfully`

**Files:** New `depends.go`, modify `cli/cli.go`

### 2.2 Health Checks: `healthcheck`

**Priority:** Critical - Required for `depends_on` conditions

**Implementation:**
```yaml
healthcheck:
  test: ["CMD", "curl", "-f", "http://localhost"]
  interval: 30s
  timeout: 10s
  retries: 3
  start_period: 10s
```

**Files:** `types.go`, `container.go`

### 2.3 Container Runtime Options

**Priority:** High - Common in production compose files

**Features:**
- `user: "1000:1000"` - Run as specific user/group
- `working_dir: /app` - Set working directory
- `stdin_open: true` / `tty: true` - Interactive mode
- `entrypoint` - Override default entrypoint
- `expose` - Internal port exposure (documentation/linking)
- `init: true` - Use init process (tini)

**Files:** `types.go`, `container.go`

### 2.4 Enhanced Networking

**Priority:** High - Common pattern for multi-tier apps

**Features:**
- Top-level `networks:` definition
- Service-level `networks:` assignment with aliases
- `network_mode: host|bridge|none|service:name`
- DNS configuration (`dns:`, `dns_search:`)
- `extra_hosts:` for /etc/hosts entries

**Files:** `types.go`, `network.go`, `container.go`

### 2.5 Enhanced Volume Support

**Priority:** High - Frequently causes issues

**Features:**
- Read-only volumes (`:ro`)
- SELinux labels (`:Z`, `:z`)
- `tmpfs:` mounts
- Long-form volume syntax

**Files:** `types.go`, `volume.go`, `format.go`

---

## Phase 3: Extended Features (Medium Priority)

### 3.1 Variable Interpolation

**Features:**
- `${VAR:-default}` - Default if unset or empty
- `${VAR-default}` - Default only if unset
- `${VAR:?error}` - Error if unset or empty
- `$$` - Escape literal dollar sign

**Files:** New `interpolate.go`, modify YAML parsing

### 3.2 Security Options

**Features:**
- `cap_add: [SYS_PTRACE]`
- `cap_drop: [NET_ADMIN]`
- `privileged: true|false`
- `security_opt: [no-new-privileges]`

**Files:** `types.go`, `container.go`

### 3.3 Resource Limits

**Features:**
```yaml
deploy:
  resources:
    limits:
      cpus: '0.5'
      memory: 512M
    reservations:
      memory: 256M
```

**Files:** `types.go`, `container.go`

### 3.4 Logging Configuration

**Features:**
```yaml
logging:
  driver: json-file
  options:
    max-size: "10m"
    max-file: "3"
```

**Files:** `types.go`, `container.go`

### 3.5 Labels & Metadata

**Features:**
- Long-form labels syntax
- `container_name:` override
- `hostname:` setting

**Files:** `types.go`, `container.go`

---

## Phase 4: Composition Features (Lower Priority)

### 4.1 Service Profiles

```yaml
services:
  debug-tools:
    profiles: [debug]
```

### 4.2 Include Directive

```yaml
include:
  - ./base.yml
  - path: ./override.yml
    env_file: .env.override
```

### 4.3 Extends

```yaml
services:
  web:
    extends:
      file: common.yml
      service: base-web
```

### 4.4 File Merging

Support for multiple `-f` flags with merge behavior.

---

## Implementation Order

### Recommended Sequence (Impact vs. Effort)

| Order | Feature | Impact | Effort | Rationale |
|-------|---------|--------|--------|-----------|
| 1 | Fix tests | Low | Low | Unblocks CI/CD |
| 2 | Go upgrade | Medium | Medium | Enables modern features |
| 3 | depends_on (simple) | High | Medium | Most requested feature |
| 4 | healthcheck | High | Low | Enables depends_on conditions |
| 5 | depends_on (conditions) | High | Medium | Complete dependency management |
| 6 | user/working_dir/tty | Medium | Low | Quick wins |
| 7 | entrypoint | Medium | Low | Quick win |
| 8 | expose | Low | Low | Quick win |
| 9 | Read-only volumes | Medium | Low | Common requirement |
| 10 | Variable interpolation | Medium | Medium | Polish feature |
| 11 | cap_add/cap_drop | Medium | Low | Security feature |
| 12 | Resource limits | Medium | Medium | Production feature |
| 13 | networks config | Medium | High | Complex but valuable |
| 14 | Logging config | Low | Low | Nice to have |
| 15 | Profiles | Low | Medium | Advanced feature |

---

## Quality Gates

### Required for Each Feature
- Unit tests with mocked Docker client
- Integration test with real Docker (where applicable)
- Documentation update
- No regressions in existing tests

### CI/CD Updates
- Upgrade GitHub Actions to ubuntu-latest
- Use Go 1.21+ in matrix
- Add golangci-lint
- Maintain codecov integration

---

## Estimated Scope

**Phase 1 (Foundation):** 4 work items
**Phase 2 (Core Features):** 5 major features
**Phase 3 (Extended):** 5 medium features
**Phase 4 (Composition):** 4 advanced features

**Total:** ~18 distinct implementation items

---

## Files to Create/Modify

### New Files
- `depends.go` - Dependency resolution
- `healthcheck.go` - Health check polling
- `interpolate.go` - Variable interpolation

### Major Modifications
- `types.go` - Expand ComposeService struct
- `container.go` - Add container config options
- `cli/cli.go` - Add startup ordering logic
- `go.mod` - Dependency updates

### Minor Modifications
- `network.go` - Enhanced network support
- `volume.go` - Volume modes
- `format.go` - Additional parsing
- All `*_test.go` - Test updates

---

## Success Criteria

1. All tests pass (including currently failing test)
2. Go 1.21+ with modern dependencies
3. depends_on with health check conditions working
4. At least 10 new Compose Spec features implemented
5. Existing 2.6x performance advantage maintained or improved
6. README updated with new capabilities
