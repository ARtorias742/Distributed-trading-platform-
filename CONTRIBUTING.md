# Contributing to Distributed Trading Platform

Thank you for your interest in contributing! This project follows production-grade standards.

## Development Setup

1. Fork and clone the repository
2. Install Go 1.22+ (see [golang.org/dl](https://golang.org/dl/))
3. Install development tools:
   ```bash
   make install
   # Or manually:
   go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
   go install honnef.co/go/tools/cmd/staticcheck@latest
   go install github.com/securego/gosec/v2/cmd/gosec@latest
   go install golang.org/x/vuln/cmd/govulncheck@latest
   ```

## Code Style

- **Go**: Standard Go formatting (`gofmt`/`goimports`)
- **Linting**: `golangci-lint` (configured in `.golangci.yml`)
- **Static Analysis**: `staticcheck`
- **Security**: `gosec` + `govulncheck`
- Run `make check-all` before committing

## Testing

```bash
# Unit tests with race detector and coverage
make test

# Verbose output
make test-verbose

# Benchmarks
go test -bench=. -benchmem ./benchmarks/
```

All tests must pass with `-race` flag before PR.

## Commit Convention

Use conventional commits:
- `feat:` new feature
- `fix:` bug fix
- `docs:` documentation
- `test:` tests
- `refactor:` code restructuring
- `chore:` maintenance
- `perf:` performance improvements

## Pull Request Process

1. Create a feature branch from `main`
2. Make changes with tests
3. Run `make check-all` (lint, vet, staticcheck, security, tests)
4. Ensure CI passes (GitHub Actions: lint, test, build, security)
5. Open PR with description of changes and benchmark results if performance-related
6. Code review required before merge

## Security

- Never commit secrets (`.env`, API keys, certificates)
- Report vulnerabilities via GitHub Security Advisories
- See `SECURITY.md` for details
- `gosec` and `govulncheck` run in CI

## Benchmarks

Performance changes must include before/after benchmarks:
```bash
go test -bench=. -benchmem ./benchmarks/
```

Results recorded in README benchmark table in **"Did X improve Y by doing Z"** format.

## Architecture Notes

- Keep packages loosely coupled (api, network, consensus, trading, monitoring, security, storage, recovery, config)
- Interfaces over concrete types for testability
- No global state (except logging/metrics which are initialized once)
- Context propagation for cancellation/timeout
