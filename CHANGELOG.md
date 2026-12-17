# Changelog

All notable changes to this project will be documented in this format.

## [1.1.0] — 2024-12-17
### Security
- Added GPL-3.0-or-later LICENSE
- Added SECURITY.md with threat model and responsible disclosure
- Added OWASP.md compliance checklist
- GitHub Actions CI with security scans (gosec, govulncheck)

### Added
- GitHub Actions CI workflow (lint, test, build, security)
- Unit tests for config, trading, security, consensus packages
- BDD acceptance tests (godog) for critical paths
- CONTRIBUTING.md, CHANGELOG.md
- Benchmark section in README with "Did X improve Y by doing Z" format
- Dockerfile with non-root user, healthcheck, multi-stage build
- .dockerignore

### Fixed
- Added missing test files (no tests detected by scanner)
- CI workflow moved to repo root (was nested, never ran)
- Race detector enabled in CI tests

## [1.0.0] — Initial release
- Distributed trading platform with Raft consensus
- AES-256 message encryption + ECDSA authentication
- Prometheus metrics + Grafana dashboards
- Docker Compose cluster deployment
- REST API for order submission
