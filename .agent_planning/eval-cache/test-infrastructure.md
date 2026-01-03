# Test Infrastructure - Meli

**Cached**: 2026-01-03 14:51:58
**Source**: project-evaluator (Phase 1 evaluation)
**Confidence**: HIGH (test infrastructure stable)

## Test Framework

**Framework**: Go stdlib `testing` (no external test frameworks)
- Uses `testing.T` for assertions
- No test helpers like testify, gomega, ginkgo

## Running Tests

### All Tests
```bash
go test -v ./...
```
Output: 15 tests in main package, 0 in cli package

### With Coverage
```bash
go test -cover ./...
```
Output: 60.7% coverage in `meli`, 0% in `cli`

### With Race Detector
```bash
go test -race ./...
```
Used in CI pipeline

### Benchmarks
```bash
go test -bench=. ./...
```
CI runs benchmarks with `-run=XXXX` to skip regular tests

## Test Files

| Test File | Source File | Status | Notes |
|-----------|-------------|--------|-------|
| auth_test.go | auth.go | ✓ | Tests auth loading |
| container_test.go | container.go | ✓ | Tests container ops |
| format_test.go | format.go | ✓ | Tests string formatting |
| image_test.go | image.go | ✓ | Tests image pull/build |
| network_test.go | network.go | ✓ | Tests network ops |
| volume_test.go | volume.go | ✓ | Tests volume ops |
| **cli_test.go** | cli/cli.go | ✗ MISSING | 0% coverage |
| **parsedotenv_test.go** | parsedotenv.go | ✗ MISSING | Untested |

## Test Patterns

### Mocking Strategy
All tests use `mockDockerClient` (defined in `types.go`):
```go
type mockDockerClient struct{}
```

Implements `APIclient` interface with stubbed methods returning:
- Successful responses (no errors)
- Hardcoded IDs, names
- Empty readers for logs/progress

**Implication**: Tests verify LOGIC, not INTEGRATION with real Docker

### Test Structure (Typical Pattern)
```go
func TestSomething(t *testing.T) {
    ctx := context.Background()
    cli := &mockDockerClient{}

    // Create test data
    dc := &DockerContainer{ /* ... */ }

    // Call function
    err := SomeFunction(ctx, cli, dc)

    // Assert no error
    if err != nil {
        t.Fatalf("expected nil, got %v", err)
    }
}
```

**No assertions library** - uses raw `if err != nil` checks

### Coverage Gaps

**Untested Flows**:
1. CLI flag parsing (`cli/cli.go`)
2. .env file parsing (`parsedotenv.go`)
3. Error conditions (most tests use happy path)
4. Real Docker integration (all mocked)
5. Concurrent operations
6. Resource cleanup on failures

**Integration Testing**:
- Done in CI, not in test suite
- `.github/workflows/ci.yml` runs real `meli -up` against Docker daemon
- Verifies 12 containers start, .env vars work, linking works

## CI Test Pipeline

### Job: tests_and_analysis
```yaml
runs-on: ubuntu-18.04
go-version: 1.13

steps:
- go vet -v -all ./...
- staticcheck (2019 version)
- go test -race -cover ./...
- go test -race -bench=. ./...
- codecov upload
```

### Integration Tests (in `build` job)
```bash
go build -race -o meli cli/cli.go
./meli -up -d -f testdata/docker-compose.yml
# Verify 12 containers running
docker exec backup ping -w3 redis
docker exec buildservice printenv | grep NAME_IN_ENV_FILE
```

## Test Quality Issues

1. **No Real Docker Testing**
   - All unit tests use mocks
   - Integration only in CI
   - Can't reproduce CI failures locally without Docker setup

2. **No Error Path Testing**
   - Most tests check happy path only
   - Few tests verify error handling
   - No tests for Docker daemon failures

3. **No Table-Driven Tests**
   - Each test case is separate function
   - No parameterized testing

4. **No Test Helpers**
   - Repeated setup code in each test
   - Could extract common test fixtures

## How to Add Tests

### For New Function
1. Create test in same package (e.g., `auth_test.go` for `auth.go`)
2. Use `mockDockerClient` for Docker operations
3. Follow pattern: setup → execute → assert
4. Add error path tests (not just happy path)

### For CLI Package
1. Create `cli/cli_test.go`
2. Test flag parsing with different inputs
3. Mock `os.Args` or use `flag.NewFlagSet()`
4. Verify correct flags set correct values

### For Integration Tests
1. Add to CI workflow (`.github/workflows/ci.yml`)
2. Use real Docker daemon
3. Verify end-to-end flows
4. Clean up containers/networks after test

## Benchmark Tests

**Current Benchmarks**: None defined in code
**CI Benchmark**: Compares `meli -up` vs `docker-compose up` timing
- Separate CI job: `benchmarks_against_docker_compose`
- Uses `time` command to measure performance

## Coverage Reporting

**Tool**: codecov.io
**CI Integration**: Uploads coverage after test run
```bash
go test -coverprofile=coverage.txt ./...
bash <(curl -s https://codecov.io/bash)
```

**Current Coverage**: 60.7% (main package only)
**Target**: Should be 70%+ for Phase 1 completion

## Static Analysis

**Tools in CI**:
1. `go vet` - Go's built-in static analyzer
2. `staticcheck` - Third-party linter (version 2019.2.3, outdated)

**Missing**:
- `golangci-lint` (not configured)
- `govulncheck` (not configured)
- Modern linters

## Recommendations for Test Improvements

1. **Add CLI tests** (currently 0%)
2. **Add parsedotenv tests** (currently untested)
3. **Add error path tests** (improve from happy-path-only)
4. **Add integration test suite** (separate from CI scripts)
5. **Update to table-driven tests** (reduce duplication)
6. **Add test helpers** (reduce setup boilerplate)
