# OWASP Top 10 (2021) Compliance Checklist

Go_Concurrency is a collection of Go concurrency practice projects (Goroutines, Mutex, Channels, WaitGroup).

| ID | Category | Status | Evidence / Mitigation |
|----|----------|--------|-----------------------|
| **A01** | Broken Access Control | ✅ | No external access in practice projects |
| **A02** | Cryptographic Failures | ✅ | No crypto in practice projects |
| **A03** | Injection | ✅ | No SQL in practice projects |
| **A04** | Insecure Design | ✅ | Race detector in CI, context cancellation |
| **A05** | Security Misconfiguration | ✅ | Non-root Docker; .dockerignore; fail-fast config |
| **A06** | Vulnerable/Outdated Components | ✅ | `govulncheck` in CI; Go 1.22+ |
| **A07** | Identification & Authentication | ✅ | Not applicable for practice projects |
| **A08** | Software & Data Integrity | ✅ | Lockfile (`go.sum`); CI builds from locked deps |
| **A09** | Security Logging & Monitoring | ✅ | Structured logs; health endpoints |
| **A10** | SSRF | ✅ | No user-supplied URLs fetched in practice projects |

## Additional Hardening

- **Race detector**: `-race` flag in CI
- **Static analysis**: `staticcheck` in CI
- **Vulnerability scanning**: `govulncheck` in CI
- **Secrets hygiene**: `.gitignore` blocks `.env*`; no secrets in code

## Verification

Run the security checks locally:
```bash
go vet ./...
staticcheck ./...
govulncheck ./...
```
