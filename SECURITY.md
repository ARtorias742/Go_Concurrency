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

- **Dependencies**: `govulncheck` in CI weekly
- **Secrets**: Never commit `.env`, API keys, certificates
- **Input Validation**: All HTTP handlers validate input
- **TLS**: Use TLS in production (configurable)

## Threat Model

| Threat | Likelihood | Impact | Mitigation |
|--------|------------|--------|------------|
| Dependency vulnerabilities | Medium | High | `govulncheck` weekly |
| Race conditions | Medium | High | `-race` detector in CI |
| Goroutine leaks | Medium | Medium | Context cancellation |
| Data races | Medium | High | `-race` detector |

## Responsible Disclosure

We appreciate responsible disclosure and will credit reporters (unless anonymity requested).
