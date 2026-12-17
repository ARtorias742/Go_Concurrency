# Contributing to Go Concurrency Practice

Thank you for your interest in contributing! This repository contains Go concurrency practice projects.

## Development Setup

1. Fork and clone the repository
2. Install Go 1.22+ (see [golang.org/dl](https://golang.org/dl/))
3. Install development tools:
   ```bash
   go install honnef.co/go/tools/cmd/staticcheck@latest
   go install golang.org/x/vuln/cmd/govulncheck@latest
   ```

## Code Style

- **Go**: Standard Go formatting (`gofmt`/`goimports`)
- **Linting**: `golangci-lint` (if configured)
- **Static Analysis**: `staticcheck`
- **Security**: `govulncheck`
- Run `go fmt ./... && go vet ./... && staticcheck ./... && govulncheck ./...` before committing

## Testing

```bash
# All tests with race detector
go test -race -coverprofile=coverage.out -covermode=atomic ./...

# Specific package
go test -v -race ./Concurrency/1_GoRoutines/...
```

## Project Structure

```
Go_Concurrency/
├── Concurrency/
│   ├── 1_GoRoutines/     # Goroutine basics
│   ├── 2_GoMutex/        # Mutex synchronization
│   ├── 3_GoChannels/     # Channel communication
│   └── 4_GoWaitGroup/    # WaitGroup synchronization
├── .github/workflows/    # CI/CD
└── Makefile              # Build commands (optional)
```

## Commit Convention

Use conventional commits:
- `feat:` new feature
- `fix:` bug fix
- `docs:` documentation
- `test:` tests
- `refactor:` code restructuring
- `chore:` maintenance

## Pull Request Process

1. Create a feature branch from `main`
2. Make changes with tests
3. Run `go fmt ./... && go vet ./... && staticcheck ./... && govulncheck ./... && go test -race ./...`
4. Ensure CI passes (GitHub Actions: build, test, vet, staticcheck, govulncheck, Docker)
5. Open PR with description of changes
6. Code review required before merge

## Security

- Never commit secrets
- Report vulnerabilities via GitHub Security Advisories
- See `SECURITY.md` for details
