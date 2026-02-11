# AGENTS.md - API Gateway Development Guide

This document provides guidelines and commands for AI agents working on this codebase.

## Project Overview

This is a Go-based API Gateway that serves as a reverse proxy for routing requests to multiple backend services. It uses Go 1.21+ and the standard library's `net/http` and `net/http/httputil` packages.

## Build Commands

```bash
# Run the gateway directly
go run main.go

# Build the gateway binary
go build -o gateway main.go

# Run with Air for hot reloading (development)
air

# Install Air for hot reloading
go install github.com/air-verse/air@latest
```

## Makefile Targets

```bash
make help      # Show available targets
make run       # Run the gateway
make build     # Build the gateway binary
make clean     # Clean build artifacts
make dev       # Run with Air (hot reloading)
make install-air  # Install Air
```

## Code Style Guidelines

### Naming Conventions

- **Variables**: Use camelCase (e.g., `service1URL`, `httpServer`)
- **Constants**: Use PascalCase or camelCase for local constants (e.g., `DefaultPort`, `maxRetries`)
- **Functions**: Use PascalCase for exported functions, camelCase for unexported (e.g., `HandleHealthCheck`, `isValidRoute`)
- **Types**: Use PascalCase (e.g., `ServiceProxy`, `GatewayConfig`)
- **Packages**: Use lowercase, single-word package names (e.g., `main`, `config`)

### Error Handling

- Use `fmt.Errorf("context: %w", err)` for wrapping errors with context
- Handle errors explicitly; avoid silently ignoring errors with `_`
- For fatal errors in initialization, use `log.Fatal()` or `panic()`
- Log errors with context: `log.Printf("failed to initialize service: %v", err)`
- Return errors from functions rather than fatal logging when caller should decide the outcome

### Imports

- Use standard library imports first, then third-party imports
- Group imports logically (std, third-party, local)
- Use Go 1.21+ modules
- Avoid unused imports (Go will reject compilation)

### Formatting

- Run `go fmt` before committing (or use `go fmt ./...` for entire project)
- Use `gofumpt` for enhanced formatting (optional but recommended)
- Keep lines under 120 characters where possible
- Use parentheses sparingly with operators

### Types and Interfaces

- Use explicit types rather than `var` inference where clarity benefits
- Prefer small, focused interfaces (e.g., `io.Reader`, not `io.ReadWriteCloser`)
- Accept interfaces, return concrete types
- Use `type` definitions for domain-specific types

### Functions

- Keep functions small and focused (ideally < 50 lines)
- Use named return parameters for documentation when return values aren't obvious
- Avoid excessive parameters; use struct parameters for many related options
- Defer cleanup operations (close files, connections) at the start of the function

### Testing

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run a specific test
go test -v -run TestFunctionName ./...

# Run tests with coverage
go test -coverprofile=coverage.out ./...
go go tool cover -func=coverage.out
```

- Create `*_test.go` files alongside source files
- Use table-driven tests for functions with multiple test cases
- Test public API functions; unexported functions can be tested via exported wrappers
- Use `t.Errorf` or `t.Fatalf` to report failures
- Name test functions: `TestFunctionName_Scenario_ExpectedBehavior`

### Logging

- Use `log` package for application logging
- Include request context in logs: `log.Printf("handling request: %s %s", r.Method, r.URL.Path)`
- Use structured logging packages (e.g., zerolog, zap) for production (not yet in this project)

### Concurrency

- Use goroutines for concurrent operations
- Use channels for communication between goroutines
- Use `sync.WaitGroup` for coordinating goroutines
- Always handle potential race conditions; use `go test -race`

### HTTP Handlers

- Use `http.HandlerFunc` for request handlers
- Log all incoming requests with method and path
- Set appropriate headers: `w.Header().Set("Content-Type", "application/json")`
- Use proper status codes: 200 for OK, 400 for bad request, 404 for not found, 500 for server errors
- Return errors as JSON: `http.Error(w, "message", statusCode)`

### Configuration

Services are configured via YAML config file with environment variable overrides.

**Config file location**: `config/config.yaml`

```yaml
gateway:
  port: 8080

services:
  - name: service1
    path: /api/service1/
    url: http://localhost:3001
  - name: service2
    path: /api/service2/
    url: http://localhost:3002
```

**Environment variable overrides**:
- `GATEWAY_PORT` - Override gateway port
- `GATEWAY_SERVICE_1_URL` - Override service 1 URL
- `GATEWAY_SERVICE_1_PATH` - Override service 1 path
- `GATEWAY_SERVICE_2_URL` - Override service 2 URL
- `GATEWAY_SERVICE_2_PATH` - Override service 2 path
- Add more services by adding entries to config.yaml (no code changes needed)

**Usage**:
```bash
# Run with default config
go run main.go

# Run with custom config path
go run main.go -config /path/to/config.yaml

# Run with environment overrides
GATEWAY_PORT=9090 GATEWAY_SERVICE_1_URL=http://localhost:4001 go run main.go
```

**Local overrides**: Create `config/config.local.yaml` (gitignored) for environment-specific settings.

### File Organization

```
api-gateway/
├── main.go           # Entry point and HTTP handlers
├── go.mod            # Module definition
├── Makefile          # Build targets
├── .air.toml         # Hot reload configuration
├── config/
│   ├── config.go    # Configuration loader
│   └── config.yaml  # Default configuration
├── README.md         # Project documentation
├── AGENTS.md         # Agent guidelines (this file)
└── tmp/              # Air temporary files (gitignored)
```

### Go Version and Tools

- **Minimum Go version**: 1.21
- **Formatter**: `go fmt`
- **Linter**: `golangci-lint` (install separately if needed)
- **Hot reload**: `air` (from .air.toml configuration)

### Pre-commit Checklist

1. `go fmt` the code
2. `go vet` passes (run: `go vet ./...`)
3. `go build` succeeds
4. Tests pass (if tests exist)
5. No unused imports or variables

### Best Practices

- Comment exported functions and types
- Keep dependencies minimal
- Use `httputil.NewSingleHostReverseProxy` for reverse proxy routing
- Document all HTTP endpoints with request/response format
- Use consistent port numbering scheme (8080 for gateway, 300X for services)
