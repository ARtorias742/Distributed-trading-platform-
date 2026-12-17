# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | ✅                 |

## Reporting a Vulnerability

Please report security vulnerabilities via **GitHub Security Advisories** (not public issues):

1. Go to the repository's **Security** tab
2. Click **Report a vulnerability**
3. Provide details and impact assessment

We will acknowledge within 48 hours and provide a timeline for fixes.

## Security Practices

- **Secrets**: Never commit `.env`, AES keys, TLS certs, or credentials
- **Dependencies**: `govulncheck` + `gosec` run in CI weekly
- **Encryption**: AES-256-CFB for P2P messages, ECDSA P-256 for authentication
- **Rate limiting**: API endpoints have per-IP rate limiting
- **Input validation**: All API inputs validated
- **Headers**: Security headers enforced where applicable

## Threat Model

| Threat | Mitigation |
|--------|------------|
| Message interception | AES-256-CFB encryption on all P2P traffic |
| Peer impersonation | ECDSA P-256 challenge-response authentication |
| Replay attacks | Nonce/timestamp in handshake, message sequencing |
| DoS via API | Rate limiting per client IP (configurable) |
| Consensus manipulation | Raft leader election with quorum |
| Dependency vulnerabilities | `govulncheck` + `gosec` in CI, Dependabot weekly |

## Responsible Disclosure

We appreciate responsible disclosure and will credit reporters (unless anonymity requested).
