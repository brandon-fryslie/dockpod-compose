# Eval Cache Index

This directory contains stable, reusable knowledge from evaluations.
Use these files to avoid re-evaluating the same aspects of the codebase.

## Cached Topics

| Topic | File | Cached | Source | Confidence |
|-------|------|--------|--------|------------|
| (empty) | - | - | - | - |

## Recently Invalidated (2026-01-04)

**test-infrastructure.md** (removed 2026-01-04):
- Added 542 lines of new tests (cli_test.go, parsedotenv_test.go)
- Coverage improved from 60.7% to 72.3%
- CI pipeline completely modernized (ubuntu-latest, Go 1.23)
- New quality gates: golangci-lint, govulncheck, coverage threshold
- Test infrastructure fundamentally changed

**architecture.md** (removed 2026-01-04):
- Breaking API changes: Buildstruct→BuildConfig, CurentDir→CurrentDir
- Public API modified for v2.0.0

**project-structure.md** (removed 2026-01-04):
- CLI interface changes: new -log-level, -log-format flags
- Structured logging (slog) additions throughout codebase

## Cache Invalidation Rules

| Topic | Invalidates When |
|-------|------------------|
| Project Structure | Files move, new packages added, directory reorganization |
| Test Infrastructure | Test framework changes, new test patterns adopted, CI changes |
| Architecture | Major refactoring, new components, dependency changes |

## Confidence Levels

- **HIGH**: Stable, unlikely to change, safe to rely on
- **MEDIUM**: May change, verify key claims before relying
- **LOW**: Likely outdated, re-evaluate before use

## How to Rebuild Cache

When cache is empty, next evaluator should:
1. Run project-evaluator to rebuild foundational knowledge
2. Focus on stable aspects (structure, patterns, architecture)
3. Avoid ephemeral findings (current bugs, test results)
