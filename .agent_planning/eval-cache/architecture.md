# Architecture - Meli

**Cached**: 2026-01-03 14:51:58
**Source**: project-evaluator (Phase 1 evaluation)
**Confidence**: HIGH (architecture stable, unlikely to change in Phase 1)

## High-Level Architecture

```
User
  ↓
meli CLI (cli/cli.go)
  ↓
Parse docker-compose.yml
  ↓
Create Network (network.go)
  ↓
Create Volumes (volume.go)
  ↓
Pull/Build Images (image.go)
  ↓
Create Containers (container.go)
  ↓
Start Containers (container.go)
  ↓
Follow Logs (if -d not set)
```

## Core Components

### 1. CLI Layer (`cli/cli.go`)
**Responsibility**: User interface, flag parsing, orchestration

**Key Functions**:
- `Cli()` - Parse command-line flags
- `main()` - Entry point, orchestrates workflow

**Flags**:
- `-up` - Start containers (required)
- `-d` - Detached mode (no log following)
- `-f <file>` - Compose file path (default: docker-compose.yml)
- `-build` - Force rebuild images
- `-v`, `-version` - Show version
- `-cpuprofile`, `-memprofile` - Profiling (debug only)

**No Subcommands**: Only supports `meli -up` (not `meli up`, `meli down`, etc.)

### 2. Docker Client Interface (`types.go`)
**Responsibility**: Abstract Docker daemon API for testing

```go
type APIclient interface {
    ImagePull(...)
    ImageBuild(...)
    ContainerCreate(...)
    ContainerStart(...)
    ContainerLogs(...)
    NetworkList(...)
    NetworkCreate(...)
    NetworkConnect(...)
    VolumeCreate(...)
    ContainerList(...)
    ContainerRemove(...)
}
```

**Implementations**:
- Production: `github.com/docker/docker/client.Client`
- Testing: `mockDockerClient` (in `types.go`)

### 3. Resource Managers

#### Image Manager (`image.go`)
**Functions**:
- `PullDockerImage()` - Pull from registry
- `BuildDockerImage()` - Build from Dockerfile

**Key Logic**:
- Registry auth (Docker Hub, Quay.io)
- Progress streaming to logs
- Tar archive creation for build context
- Socket file filtering (fixed in commit 8652152)

#### Container Manager (`container.go`)
**Functions**:
- `CreateContainer()` - Create container config
- `ContainerStart()` - Start container
- `ContainerLogs()` - Stream logs

**Key Logic**:
- Parse ports, volumes, environment vars
- Link containers (legacy Docker linking)
- Apply restart policies
- Log streaming with goroutines

#### Network Manager (`network.go`)
**Functions**:
- `GetNetwork()` - Find or create network
- `ConnectNetwork()` - Connect container to network

**Key Logic**:
- One network per compose project
- Network name based on compose file path

#### Volume Manager (`volume.go`)
**Functions**:
- `CreateDockerVolume()` - Create named volumes

**Key Logic**:
- Volume names from compose file `volumes:` section

### 4. Utilities

#### Format Utilities (`format.go`)
**Functions**:
- `formatContainerName()` - Generate unique container names
- `formatLabels()` - Parse label strings
- `formatPorts()` - Parse port mappings
- `formatServiceVolumes()` - Parse volume syntax
- `formatRegistryAuth()` - Encode auth for Docker API
- `formatComposePath()` - Normalize compose file paths

**Note**: Heavy use of magic rune numbers (58 for ':', 61 for '=')

#### Environment Parser (`parsedotenv.go`)
**Functions**:
- `ParseEnvFile()` - Parse .env files

**Format**: `KEY=VALUE` lines, skip comments

### 5. Authentication (`auth.go`)
**Responsibility**: Load Docker registry credentials

**Functions**:
- `LoadAuth()` - Read Docker config.json
- Decode base64 auth strings
- Support Docker Hub and Quay.io

**Location**: `~/.docker/config.json` (hardcoded)

## Data Flow

### Startup Flow
1. Parse flags → validate
2. Read docker-compose.yml → parse YAML
3. Create/find network → get network ID
4. Create volumes → get volume IDs
5. For each service:
   - Pull or build image
   - Create container config
   - Create container → get container ID
   - Start container
   - Connect to network
   - Stream logs (if not detached)

### Concurrency Model
- `golang.org/x/sync/errgroup` for parallel operations
- One goroutine per service
- Synchronization via errgroup (first error stops all)
- Log streaming uses separate goroutines

### Error Handling
- Uses `github.com/pkg/errors` for wrapping (deprecated)
- Errors propagate up to main, exit with non-zero
- No retry logic
- No cleanup on partial failure (containers may be left running)

## Key Design Decisions

### 1. Single Network Per Project
- All services in one Docker network
- Network name: based on compose file path
- **Limitation**: No custom networks, no multi-network services

### 2. Container Naming
- Pattern: `meli_<service_name><formatted_path>`
- **Limitation**: One container per service (no scaling)

### 3. No Service Dependencies
- Services start in parallel (errgroup)
- **Limitation**: No `depends_on`, no startup ordering

### 4. Legacy Docker Linking
- Uses Docker `links:` (deprecated feature)
- **Risk**: May not work with modern Docker

### 5. No State Tracking
- No state file (unlike docker-compose)
- Can't track what was created
- **Limitation**: Hard to implement `meli down`

## Dependencies (External)

### Docker SDK
- `github.com/docker/docker` v1.13.1 (2017, via replace directive to 2019 version)
- **All operations depend on this**
- **Upgrade will affect**: All `*Manager` components

### Other Dependencies
- `gopkg.in/yaml.v3` - Compose file parsing
- `github.com/pkg/errors` - Error wrapping (deprecated)
- `golang.org/x/sync/errgroup` - Concurrency
- `github.com/docker/go-connections` - Docker types
- `github.com/docker/docker-credential-helpers` - Auth

## Type System

### Core Types (`types.go`)

```go
type DockerComposeConfig struct {
    Version  string
    Services map[string]ComposeService
    Volumes  map[string]string
}

type ComposeService struct {
    Image       string
    Ports       []string
    Labels      []string
    Environment []string
    Command     string
    Restart     string
    Build       Buildstruct  // typo, should be BuildStruct
    Volumes     []string
    Links       []string
    EnvFile     []string
}

type DockerContainer struct {
    ServiceName       string
    ComposeService    ComposeService
    NetworkID         string
    NetworkName       string
    FollowLogs        bool
    DockerComposeFile string
    ContainerID       string
    LogMedium         io.Writer
    CurentDir         string  // typo, should be CurrentDir
    Rebuild           bool
    EnvFile           []string
}
```

### Interface Design
- `APIclient` interface enables testing
- All functions take `context.Context` (good practice)
- Functions take `*DockerContainer` (mutable state)

## Architectural Limitations (Roadmap Blockers)

### Prevents Phase 2 Features:
1. **No dependency resolution** → Blocks `depends_on`
2. **No health checking** → Blocks `healthcheck` integration
3. **Single network only** → Blocks `networks:` support
4. **No service scaling** → Blocks `deploy.replicas`
5. **No state tracking** → Blocks `meli down`, `meli ps`

### Requires Refactoring:
- Network creation logic (need multi-network support)
- Container naming (need suffix for scaling)
- Startup orchestration (need dependency graph)

## Security Considerations

### Current State:
- Reads credentials from `~/.docker/config.json`
- No credential encryption (relies on Docker's storage)
- No validation of compose file contents
- No sandboxing of build contexts

### Risks:
- Path traversal in build context (mitigated by Docker daemon)
- Arbitrary code execution in Dockerfile (inherent to Docker)
- Credential exposure in logs (not currently an issue)

## Performance Characteristics

### Parallelization:
- Services start in parallel (good)
- Limited by Docker daemon concurrency
- No rate limiting

### Memory:
- Streaming logs → bounded memory
- Tar archives → uses `sync.Pool` for buffers
- YAML parsing → entire file in memory (acceptable for compose files)

### Bottlenecks:
- Docker daemon API calls (network I/O)
- Image pulls (registry network speed)
- Image builds (CPU, disk I/O)

## Code Organization Philosophy

### Flat Structure:
- Most code in root package
- No `internal/`, `pkg/`, `cmd/` structure
- **Reason**: Small codebase, single binary

### Function-Oriented:
- Functions take data as parameters
- Minimal use of methods
- **Reason**: Simplicity, testability

### Minimal Dependencies:
- Prefer stdlib where possible
- Few external libraries
- **Reason**: Fast builds, small binary

## Future Architecture Needs (Phase 2+)

### For Compose Spec Compliance:
1. **Dependency Graph**: Topological sort for `depends_on`
2. **Multi-Network**: Map services to multiple networks
3. **Health Checks**: Poll health, block dependents
4. **State Management**: Track created resources for cleanup
5. **Service Scaling**: Support multiple containers per service

### Potential Refactors:
- Introduce `ServiceManager` (orchestrate service lifecycle)
- Introduce `StateStore` (track created resources)
- Introduce `DependencyResolver` (build dependency graph)
- Split `container.go` (too many responsibilities)
