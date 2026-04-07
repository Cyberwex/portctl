# Architecture

## Overview

portctl is structured as a layered CLI application:

```
┌──────────────────────────────────────┐
│  CLI Layer (cmd/portctl/)            │  Cobra commands, flags, user interaction
├──────────────────────────────────────┤
│  Output Layer (internal/output/)     │  Table, JSON, plain formatting
├──────────────────────────────────────┤
│  Business Logic                      │
│  ┌─────────┐ ┌────────┐ ┌─────────┐ │
│  │ Scanner  │ │ Killer │ │  Guard  │ │  Core domain logic
│  └─────────┘ └────────┘ └─────────┘ │
├──────────────────────────────────────┤
│  Platform Layer                      │
│  ┌─────────┐ ┌────────┐ ┌─────────┐ │
│  │ Linux   │ │ Darwin │ │ Docker  │ │  OS-specific implementations
│  └─────────┘ └────────┘ └─────────┘ │
└──────────────────────────────────────┘
```

## Key Interfaces

### PortScanner

```go
type PortScanner interface {
    Scan(ctx context.Context, opts ScanOptions) ([]PortEntry, error)
}
```

Implemented per-OS: `LinuxScanner` reads `/proc/net/tcp` directly, `DarwinScanner` parses `lsof` output.

### ProcessKiller

```go
type ProcessKiller interface {
    Kill(ctx context.Context, pid int, signal os.Signal) error
    KillByPort(ctx context.Context, port int, opts KillOptions) error
}
```

Wraps `syscall.Kill` with graceful shutdown (SIGTERM, wait, SIGKILL) and confirmation prompts.

### DockerClient

```go
type DockerClient interface {
    ListContainers(ctx context.Context) ([]ContainerPort, error)
    StopContainer(ctx context.Context, id string) error
}
```

Wraps the Docker Engine API. Returns port mappings that get merged into the scanner output.

## Data Flow

### Scan

```
User runs "portctl scan"
  → cobra parses flags
    → Scanner.Scan() called with ScanOptions
      → OS-specific impl reads port data
      → If --docker: DockerClient.ListContainers() merges container info
    → Output formatter renders []PortEntry
  → Printed to stdout
```

### Kill

```
User runs "portctl kill 3000"
  → Scanner.Scan() finds PID on port 3000
    → Confirm.Ask() shows what will be killed
      → User confirms
        → Killer.Kill() sends SIGTERM
          → Waits graceful_timeout
            → If still alive: sends SIGKILL
```

### Watch

```
User runs "portctl watch"
  → bubbletea program starts
    → Every tick (default 1s):
      → Scanner.Scan() refreshes data
      → TUI model updates table
    → User interacts (filter, sort, kill)
```

## Platform Abstraction

OS-specific code is isolated behind interfaces and build tags. The rest of the application is platform-agnostic.

```
internal/scanner/
  scanner.go    # Interface + NewScanner() factory
  types.go      # Shared types (PortEntry, ScanOptions)
  linux.go      # //go:build linux — reads /proc
  darwin.go     # //go:build darwin — runs lsof
```

This makes adding Windows support straightforward: implement the interface in `windows.go` with `//go:build windows`.

## Dependencies

The project minimizes external dependencies. The main ones are:

- **cobra** — CLI framework (generates completions, handles subcommands)
- **bubbletea/lipgloss/bubbles** — TUI framework (Elm architecture)
- **docker/docker** — Docker Engine API client

Everything else uses the Go standard library.
