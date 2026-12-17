# Go Concurrency Practice

Go concurrency practice projects covering Goroutines, Mutex, Channels, and WaitGroup synchronization patterns.

## Projects

| Project | Description | Path |
|---------|-------------|------|
| **1_GoRoutines** | Goroutine basics and lifecycle | `Concurrency/1_GoRoutines/` |
| **2_GoMutex** | Mutex synchronization patterns | `Concurrency/2_GoMutex/` |
| **3_GoChannels** | Channel communication patterns | `Concurrency/3_GoChannels/` |
| **4_GoWaitGroup** | WaitGroup synchronization | `Concurrency/4_GoWaitGroup/` |

## Quick Start

```bash
# Clone and enter project
git clone https://github.com/ARtorias742/Go_Concurrency.git
cd Go_Concurrency

# Run Goroutines example
cd Concurrency/1_GoRoutines
go run main.go

# Run Mutex example
cd ../2_GoMutex
go run main.go

# Run Channels example
cd ../3_GoChannels
go run main.go

# Run WaitGroup example
cd ../4_GoWaitGroup
go run main.go
```

## Requirements

- Go 1.22+
- Docker (optional, for containerized deployment)

## Testing

```bash
# Run all tests with race detector
go test -race -coverprofile=coverage.out -covermode=atomic ./...

# Run tests for specific project
go test -v -race ./Concurrency/1_GoRoutines/...
```

## Docker

```bash
# Build Goroutines example image
cd Concurrency/1_GoRoutines
docker build -t go-concurrency-goroutines .

# Run container
docker run -p 8080:8080 go-concurrency-goroutines
```

## CI/CD

GitHub Actions workflow runs on every PR:
- Build & test with race detector
- Go vet & staticcheck
- govulncheck for vulnerabilities
- Docker build test
- Security audit (govulncheck)

## License

GPL-3.0-or-later — see [LICENSE](LICENSE)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md)

## Security

See [SECURITY.md](SECURITY.md)
