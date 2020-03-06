# Contributing to GeoEngine

## Development Workflow

1. Fork and clone the repository
2. Run `./scripts/setup-dev.sh` to install tools
3. Create a feature branch: `git checkout -b feat/GEO-123-short-desc`
4. Make changes with tests
5. Ensure `make lint` and `make test` pass
6. Open a PR with a clear description referencing the ticket

## Code Standards

- Go version: 1.22+
- All public functions must have documentation comments explaining *why*, not *what*
- Error handling: wrap with `fmt.Errorf("...: %w", err)`; never swallow errors
- Context propagation: always accept `context.Context` as first parameter for I/O-bound functions
- No `panic` in production code paths
- Keep functions under 50 lines; split god files (>300 lines) into cohesive units

## Testing Requirements

- Unit tests for all domain logic
- Integration tests for repository and index implementations
- Benchmarks for hot paths (spatial queries, serialization)
- Target coverage: >70% for application layer, >60% overall

## Commit Message Format

```
<type>(<scope>): <subject>

<body>

Refs: <ticket>
```

Types: feat, fix, refactor, perf, test, docs, chore, security
