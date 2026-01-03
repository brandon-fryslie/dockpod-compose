# Eval Cache Index

This directory contains stable, reusable knowledge from evaluations.
Use these files to avoid re-evaluating the same aspects of the codebase.

## Cached Topics

| Topic | File | Cached | Source | Confidence |
|-------|------|--------|--------|------------|
| Project Structure | project-structure.md | 2026-01-03 14:51:58 | project-evaluator | HIGH |
| Test Infrastructure | test-infrastructure.md | 2026-01-03 14:51:58 | project-evaluator | HIGH |
| Architecture | architecture.md | 2026-01-03 14:51:58 | project-evaluator | HIGH |

## What's Cached Here

**Project Structure** (`project-structure.md`):
- Directory layout
- File organization
- Package structure
- Build artifacts
- Notable patterns

**Test Infrastructure** (`test-infrastructure.md`):
- How to run tests
- Test patterns
- Coverage gaps
- CI test pipeline
- How to add new tests

**Architecture** (`architecture.md`):
- High-level design
- Component responsibilities
- Data flows
- Concurrency model
- Dependencies
- Architectural limitations

## What's NOT Cached Here

**Ephemeral findings** (keep in STATUS/EVAL files):
- Specific bugs found
- Current test pass/fail results
- Completion verdicts (COMPLETE/INCOMPLETE)
- Specific code quality issues

**Point-in-time assessments**:
- Test coverage percentages (changes frequently)
- Dependency versions (will change during Phase 1)
- CI pipeline status (being modernized)

## How to Use This Cache

1. **Before evaluating**: Read relevant cache files to understand context
2. **During evaluation**: Reference cache instead of re-discovering
3. **After evaluation**: Update cache if structure/patterns change
4. **When invalidated**: Mark with confidence level, re-evaluate if needed

## Cache Invalidation Rules

| Topic | Invalidates When |
|-------|------------------|
| Project Structure | Files move, new packages added, directory reorganization |
| Test Infrastructure | Test framework changes, new test patterns adopted |
| Architecture | Major refactoring, new components, dependency changes |

**Note**: Phase 1 modernization should NOT invalidate architecture cache (no new features, only upgrades).

## Confidence Levels

- **HIGH**: Stable, unlikely to change, safe to rely on
- **MEDIUM**: May change, verify key claims before relying
- **LOW**: Likely outdated, re-evaluate before use

Current cache: All HIGH confidence (as of 2026-01-03)
