# Contributing to portctl

Thanks for wanting to contribute! Here's everything you need to get started.

## Development Setup

### Prerequisites

- Go 1.22 or later
- golangci-lint (`brew install golangci-lint` or see [install docs](https://golangci-lint.run/usage/install/))
- Docker (optional, for Docker integration testing)

### Clone and Build

```bash
git clone https://github.com/Cyberwex/portctl.git
cd portctl
make build
./bin/portctl scan
```

### Useful Commands

```bash
make help       # Show all available commands
make test       # Run tests
make lint       # Run linter
make build      # Build binary
make fmt        # Format code
```

## Project Structure

- `cmd/portctl/` — CLI commands (one file per command)
- `internal/scanner/` — Port/process discovery (OS-specific implementations)
- `internal/killer/` — Process termination logic
- `internal/tui/` — Terminal UI (bubbletea)
- `internal/guard/` — Background daemon
- `internal/output/` — Output formatters (table, JSON, plain)
- `internal/config/` — Configuration loading
- `pkg/portctl/` — Public API for embedding in other Go projects

## How to Contribute

### Reporting Bugs

Use the [bug report template](https://github.com/Cyberwex/portctl/issues/new?template=bug_report.md). Include your OS, architecture, and portctl version.

### Suggesting Features

Use the [feature request template](https://github.com/Cyberwex/portctl/issues/new?template=feature_request.md). Include example commands showing how you'd use it.

### Submitting Code

1. Fork the repo
2. Create a branch: `git checkout -b feature/my-feature`
3. Make your changes
4. Run `make lint` and `make test`
5. Commit with a descriptive message
6. Push and open a PR

### Commit Messages

Follow conventional commits:

```
feat: add --timeout flag to kill command
fix: handle zombie processes in scanner
docs: update README installation section
test: add tests for Darwin scanner
refactor: extract port parsing to helper
```

### Code Style

- Run `make fmt` before committing
- All exported functions need godoc comments
- Use `context.Context` for anything that does I/O
- Return errors, don't panic
- Use table-driven tests
- OS-specific code goes in files with build tags (`linux.go`, `darwin.go`)

## Adding a New Command

1. Create `cmd/portctl/mycommand.go`
2. Define a cobra command
3. Register it in `root.go`
4. Add tests
5. Update README.md and docs/commands.md
6. Update CHANGELOG.md

## Adding OS Support

OS-specific code lives in `internal/scanner/`. Each OS has its own file with a build tag:

```go
//go:build linux

package scanner
```

To add a new OS:
1. Create `internal/scanner/newos.go` with the appropriate build tag
2. Implement the `PortScanner` interface
3. Register it in the factory in `scanner.go`
4. Add CI testing for that OS

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
