# CLAUDE.md — portctl

> Universal port & process manager for developers.
> "lsof meets htop meets docker ps" — one command to see everything on your machine.

## Project Identity

- **Name**: portctl
- **Tagline**: "Never google 'kill process on port' again"
- **License**: MIT
- **Language**: Go 1.22+
- **Target**: macOS, Linux (Windows — future)
- **Install**: `go install github.com/Cyberwex/portctl@latest` / `brew install portctl` / `curl -sSfL | sh`

---

## Architecture Overview

```
portctl/
├── cmd/                    # CLI entrypoints (cobra commands)
│   └── portctl/
│       ├── main.go         # Entry point
│       ├── root.go         # Root command, global flags
│       ├── scan.go         # `portctl scan` command
│       ├── kill.go         # `portctl kill` command
│       ├── watch.go        # `portctl watch` command (TUI)
│       ├── guard.go        # `portctl guard` command (daemon)
│       ├── info.go         # `portctl info` command
│       └── version.go      # `portctl version` command
│
├── internal/               # Private packages (not importable by others)
│   ├── scanner/            # Port/process discovery engine
│   │   ├── scanner.go      # Main Scanner interface & factory
│   │   ├── linux.go        # Linux: /proc/net/tcp + /proc/{pid}
│   │   ├── darwin.go       # macOS: lsof -iTCP -sTCP:LISTEN -nP
│   │   ├── types.go        # PortEntry, ProcessInfo structs
│   │   └── scanner_test.go
│   │
│   ├── docker/             # Docker container integration
│   │   ├── client.go       # Docker API client wrapper
│   │   ├── mapper.go       # Map container ports to host ports
│   │   └── docker_test.go
│   │
│   ├── killer/             # Process termination logic
│   │   ├── killer.go       # Kill by port, PID, name; graceful/force
│   │   ├── confirm.go      # Interactive confirmation prompts
│   │   └── killer_test.go
│   │
│   ├── tui/                # Terminal UI (bubbletea)
│   │   ├── app.go          # Main bubbletea model
│   │   ├── table.go        # Port table component
│   │   ├── detail.go       # Detail panel component
│   │   ├── filter.go       # Filter/search component
│   │   ├── styles.go       # lipgloss styles
│   │   ├── keys.go         # Key bindings
│   │   └── tui_test.go
│   │
│   ├── guard/              # Background daemon
│   │   ├── daemon.go       # Daemon lifecycle (start/stop/status)
│   │   ├── watcher.go      # Port conflict detection loop
│   │   ├── notifier.go     # Desktop notifications (OS-native)
│   │   └── guard_test.go
│   │
│   ├── output/             # Output formatting
│   │   ├── table.go        # Pretty table output
│   │   ├── json.go         # JSON output
│   │   ├── plain.go        # Plain/script-friendly output
│   │   └── output_test.go
│   │
│   └── config/             # Configuration
│       ├── config.go       # Config loading (~/.config/portctl/config.yaml)
│       └── config_test.go
│
├── pkg/                    # Public API (importable by other Go projects)
│   └── portctl/
│       ├── portctl.go      # Public API: Scan(), Kill(), Watch()
│       └── portctl_test.go
│
├── scripts/                # Build & release scripts
│   ├── install.sh          # curl-pipe-sh installer
│   └── completions.sh      # Shell completions generator
│
├── .github/
│   ├── workflows/
│   │   ├── ci.yml          # Test + lint on PR
│   │   ├── release.yml     # GoReleaser on tag push
│   │   └── codeql.yml      # Security scanning
│   ├── ISSUE_TEMPLATE/
│   │   ├── bug_report.md
│   │   └── feature_request.md
│   ├── PULL_REQUEST_TEMPLATE.md
│   └── FUNDING.yml
│
├── docs/
│   ├── architecture.md     # Detailed architecture doc
│   ├── contributing.md     # Contribution guide
│   └── commands.md         # Full command reference
│
├── go.mod
├── go.sum
├── .goreleaser.yml         # GoReleaser config (cross-compile + brew)
├── .golangci.yml           # Linter config
├── Makefile                # dev commands: build, test, lint, install
├── LICENSE                 # MIT
├── README.md               # Beautiful README with GIFs/screenshots
├── CHANGELOG.md            # Keep a changelog format
├── CLAUDE.md               # This file
└── .gitignore
```

---

## Core Dependencies

| Package | Purpose | Why this one |
|---------|---------|--------------|
| `github.com/spf13/cobra` | CLI framework | Industry standard, auto completions |
| `github.com/charmbracelet/bubbletea` | TUI framework | Best Go TUI lib, beautiful defaults |
| `github.com/charmbracelet/lipgloss` | TUI styling | Pairs with bubbletea |
| `github.com/charmbracelet/bubbles` | TUI components | Tables, spinners, text inputs |
| `github.com/docker/docker` | Docker API | Official client |
| `github.com/fatih/color` | Colored output | Simple, widely used |
| `github.com/olekukonez/tablewriter` | ASCII tables | For non-TUI table output |
| `gopkg.in/yaml.v3` | Config parsing | Standard YAML |
| `github.com/stretchr/testify` | Testing | Assertions + mocks |

---

## Commands Reference

### `portctl scan`
Scan all listening ports and display processes.

```
portctl scan                    # All listening ports
portctl scan --port 3000        # Specific port
portctl scan --range 8000-9000  # Port range
portctl scan --docker           # Include Docker containers
portctl scan --json             # JSON output
portctl scan --filter node      # Filter by process name
```

Output columns: PORT | PROTO | PID | PROCESS | USER | CPU | MEM | UPTIME | DOCKER

### `portctl kill`
Kill processes by port, with safety checks.

```
portctl kill 3000               # Kill process on port 3000
portctl kill 3000 8080 4200     # Kill multiple ports
portctl kill --name node        # Kill by process name
portctl kill --force            # SIGKILL (no graceful)
portctl kill --dry-run          # Show what would be killed
portctl kill --all-node         # Kill all Node.js processes
```

Safety: always shows what will be killed + asks confirmation (unless --yes flag).

### `portctl watch`
Interactive TUI dashboard (live-updating).

```
portctl watch                   # Full TUI dashboard
portctl watch --interval 2s     # Custom refresh interval
```

Features:
- Live-updating table of all ports/processes
- Search/filter with `/`
- Sort by any column with arrow keys
- Kill process with `k` or `d`
- Detail panel with `Enter`
- Docker container info inline

### `portctl guard`
Background daemon that alerts on port conflicts.

```
portctl guard start             # Start daemon
portctl guard stop              # Stop daemon
portctl guard status            # Daemon status
portctl guard logs              # View daemon logs
```

Features:
- Detects when two processes fight for the same port
- Desktop notification (macOS: osascript, Linux: notify-send)
- Configurable watched ports in config
- PID file at ~/.config/portctl/guard.pid

### `portctl info <port>`
Detailed info about a specific port.

```
portctl info 3000               # Everything about port 3000
```

Shows: PID, process tree, open files, network connections, environment variables, Docker container (if applicable), listening since, CPU/memory usage.

### Global Flags

```
--json          Output as JSON
--no-color      Disable colors
--quiet         Minimal output
--verbose       Debug logging
--config        Custom config path
```

---

## Coding Conventions

### Go Style
- Follow standard `gofmt` / `goimports`
- Use `golangci-lint` with config in `.golangci.yml`
- Error wrapping: `fmt.Errorf("scanning ports: %w", err)`
- Context propagation: pass `context.Context` to anything that does I/O
- No globals — inject dependencies via structs
- Interfaces for testability (Scanner, Killer, DockerClient)
- Table-driven tests with `testify`

### Naming
- Packages: lowercase, single word (`scanner`, `killer`, `tui`)
- Interfaces: verb-noun (`PortScanner`, `ProcessKiller`)
- Exported functions: descriptive (`ScanListeningPorts`, not `Scan`)
- Test files: `*_test.go` in same package
- Build tags for OS: `//go:build linux` / `//go:build darwin`

### Error Handling
- Return errors, don't panic
- Use `fmt.Errorf` with `%w` for wrapping
- CLI layer handles user-facing error messages with color
- Internal packages return structured errors

### Documentation
- Every exported function has a godoc comment
- Every package has a `doc.go` with package overview
- README has install, quickstart, full reference, GIFs
- CHANGELOG follows keepachangelog.com format

---

## Development Phases

### Phase 1: Foundation (scan + kill)
**Goal**: Working `portctl scan` and `portctl kill` on macOS + Linux.

Tasks:
1. Initialize Go module, install deps, setup Makefile
2. Implement `internal/scanner/types.go` — define PortEntry struct
3. Implement `internal/scanner/linux.go` — parse /proc/net/tcp + /proc/{pid}
4. Implement `internal/scanner/darwin.go` — parse lsof output
5. Implement `internal/scanner/scanner.go` — factory, interface
6. Implement `internal/output/table.go` — pretty terminal table
7. Implement `internal/output/json.go` — JSON formatter
8. Implement `cmd/portctl/root.go` — cobra root command
9. Implement `cmd/portctl/scan.go` — scan command with flags
10. Implement `internal/killer/killer.go` — kill by port logic
11. Implement `internal/killer/confirm.go` — confirmation prompt
12. Implement `cmd/portctl/kill.go` — kill command with flags
13. Write tests for scanner (mock /proc data, mock lsof output)
14. Write tests for killer
15. Setup `.golangci.yml`, run linter, fix issues

**Deliverable**: `portctl scan` and `portctl kill 3000` work on real system.

### Phase 2: Docker Integration
**Goal**: Show Docker container ports alongside system ports.

Tasks:
1. Implement `internal/docker/client.go` — Docker API connection
2. Implement `internal/docker/mapper.go` — container-to-port mapping
3. Integrate Docker data into scanner output
4. Add `--docker` flag to scan command
5. Add DOCKER column to table output
6. Handle Docker not installed / not running gracefully
7. Write tests with mock Docker client

**Deliverable**: `portctl scan --docker` shows container names next to ports.

### Phase 3: TUI Dashboard (watch)
**Goal**: Beautiful interactive terminal dashboard.

Tasks:
1. Implement `internal/tui/styles.go` — lipgloss theme
2. Implement `internal/tui/table.go` — sortable port table
3. Implement `internal/tui/filter.go` — search/filter component
4. Implement `internal/tui/detail.go` — detail panel
5. Implement `internal/tui/keys.go` — keybindings
6. Implement `internal/tui/app.go` — main model, tick-based refresh
7. Implement `cmd/portctl/watch.go` — watch command
8. Add kill-from-TUI (press `k` on selected row)
9. Add Docker info in detail panel
10. Polish: loading spinner, empty states, help bar

**Deliverable**: `portctl watch` — fully interactive live dashboard.

### Phase 4: Guard Daemon
**Goal**: Background process that alerts on port conflicts.

Tasks:
1. Implement `internal/guard/watcher.go` — poll loop, conflict detection
2. Implement `internal/guard/notifier.go` — OS-native notifications
3. Implement `internal/guard/daemon.go` — daemonize, PID file, logging
4. Implement `cmd/portctl/guard.go` — guard start/stop/status/logs
5. Add config file support (`~/.config/portctl/config.yaml`)
6. Implement `internal/config/config.go` — config loading
7. Write tests for conflict detection logic

**Deliverable**: `portctl guard start` runs in background, sends notification on conflict.

### Phase 5: Info Command + Polish
**Goal**: Deep-dive command + production polish.

Tasks:
1. Implement `cmd/portctl/info.go` — detailed port info
2. Add process tree display (parent PID chain)
3. Add environment variables display (with sensitive masking)
4. Add network connections display (established connections)
5. Implement `cmd/portctl/version.go` — version with build info
6. Add shell completions (bash, zsh, fish) via cobra
7. Add `--plain` output mode for scripting
8. Performance optimization: parallel scanning, caching

**Deliverable**: Feature-complete CLI tool.

### Phase 6: Release & Distribution
**Goal**: One-command install from anywhere.

Tasks:
1. Setup `.goreleaser.yml` — cross-compile macOS/Linux, amd64/arm64
2. Create `scripts/install.sh` — curl installer
3. Setup GitHub Actions CI (`ci.yml`) — test + lint on every PR
4. Setup GitHub Actions release (`release.yml`) — GoReleaser on tag
5. Create Homebrew tap repository (`homebrew-tap`)
6. Write comprehensive README with:
   - Badges (CI, Go version, license, release)
   - Install instructions (3 methods)
   - Quick start (3 commands)
   - Full command reference
   - GIF/screenshot demos
   - Comparison table (vs lsof, vs netstat, vs fuser)
   - Architecture section
   - Contributing guide
7. Create CHANGELOG.md with v0.1.0 entry
8. Create GitHub issue templates
9. Create GitHub PR template
10. Add CodeQL security scanning workflow
11. Tag v0.1.0, trigger release

**Deliverable**: `brew install Cyberwex/tap/portctl` works. `curl -sSfL ... | sh` works.

### Phase 7: Community & Growth
**Goal**: Make it discoverable and contributor-friendly.

Tasks:
1. Write docs/architecture.md — deep architecture docs
2. Write docs/contributing.md — contribution guide
3. Write docs/commands.md — generated command reference
4. Add "Good first issue" labels to GitHub issues
5. Submit to awesome-go list
6. Post on Reddit (r/golang, r/commandline)
7. Post on Hacker News
8. Add `pkg/portctl/` — public Go API for embedding
9. Add benchmarks
10. Add integration tests

---

## Config File Format

Location: `~/.config/portctl/config.yaml`

```yaml
# portctl configuration
scan:
  docker: true              # Always include Docker
  interval: 1s              # Default refresh for watch
  columns:                  # Visible columns
    - port
    - proto
    - pid
    - process
    - user
    - docker

guard:
  enabled: false
  watch_ports: [3000, 8080, 5432, 6379]
  notify: true
  log_file: ~/.config/portctl/guard.log

output:
  color: true
  format: table             # table | json | plain

kill:
  confirm: true             # Always ask confirmation
  graceful_timeout: 5s      # Wait before SIGKILL
```

---

## Quality Checklist (before every PR)

- [ ] `make lint` passes (golangci-lint)
- [ ] `make test` passes with >80% coverage
- [ ] `make build` succeeds on local OS
- [ ] All exported functions have godoc comments
- [ ] Error messages are user-friendly (no raw Go errors to stdout)
- [ ] New features have corresponding tests
- [ ] CHANGELOG.md updated
- [ ] No hardcoded paths or OS assumptions without build tags

---

## Key Design Decisions

1. **Why cobra**: Auto-generates completions, well-documented, massive ecosystem
2. **Why bubbletea**: The Elm architecture makes TUI state management sane
3. **Why /proc parsing on Linux**: Faster than shelling out to lsof/ss
4. **Why lsof on macOS**: No /proc on macOS, lsof is the standard
5. **Why not Windows yet**: Different API (netstat/Get-NetTCPConnection), add in v0.2
6. **Why MIT**: Maximum adoption for dev tools
7. **Why separate pkg/ and internal/**: pkg/ is the public API for embedding, internal/ is private implementation

## Claude Code Hooks

When working on this project in Claude Code, always follow this checklist:

1. Run `make lint` after writing any Go code — do not commit if lint fails
2. Run `make test` after any logic change — new code must not break existing tests
3. Every exported function, type, and const must have a godoc comment
4. Error messages shown to the user must be human-readable — never print raw Go errors like `open /proc/net/tcp: permission denied`, instead print `Error: cannot read network info (try running with sudo)`
5. Before creating a new file, check CLAUDE.md architecture tree — file must fit the existing structure
6. Never add a dependency without justification — check if stdlib can do the job first
7. OS-specific code must always use build tags (`//go:build linux` / `//go:build darwin`), never runtime checks like `if runtime.GOOS == "linux"`
8. All CLI output must respect `--json`, `--no-color`, and `--quiet` global flags

---

## Pre-commit Hooks

Install pre-commit hooks so lint and format run before every commit:

```bash
# Install (add to Makefile as `make hooks`)
cp scripts/pre-commit .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
```

The hook script lives at `scripts/pre-commit` (see below).

---

## Dependabot

Auto-updates Go dependencies weekly. Config at `.github/dependabot.yml`.
Dependabot opens PRs automatically — CI runs tests on them, you just review and merge.

---

## Security

- CodeQL runs on every push to main (`.github/workflows/codeql.yml`)
- `gosec` is included in golangci-lint config for Go-specific security checks
- Never shell out to external commands on Linux — parse `/proc` directly (avoids injection)
- On macOS, `lsof` arguments are hardcoded constants, never interpolated from user input
- Sensitive env vars in `portctl info` are masked by default (`DB_PASSWORD=****`)

---

## Release Checklist

Before tagging a new version:

- [ ] All tests pass on both macOS and Linux CI
- [ ] CHANGELOG.md updated with new version section
- [ ] Version string in code matches tag (handled by ldflags, but verify)
- [ ] `make build` produces working binary
- [ ] README install instructions reference correct version
- [ ] Shell completions generate without errors
- [ ] `goreleaser check` passes locally