# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-04-07

### Added

- **`portctl scan`** -- scan all listening TCP ports with process details
  - `--port`, `--range`, `--filter` flags for targeted scanning
  - `--docker` flag to include Docker container port mappings
  - `--json`, `--plain` output modes for scripting and piping
  - Sorted by port number, right-aligned numeric columns, LOCAL_ADDR column
- **`portctl kill`** -- terminate processes by port with safety checks
  - Confirmation prompt before killing (skip with `--yes`)
  - `--force` for SIGKILL, `--dry-run` to preview
  - Graceful shutdown: SIGTERM, wait, then SIGKILL after timeout
- **`portctl watch`** -- interactive TUI dashboard (Bubble Tea)
  - Live-updating table with configurable refresh interval
  - Inline search/filter by port number or process name
  - Sort cycling across 5 columns (port, PID, process, user, uptime)
  - Detail panel showing full process info on Enter
  - Kill process with confirmation from within the TUI
  - Help overlay, empty state, terminal-too-small handling
  - Adaptive color scheme for light and dark terminals
- **`portctl guard`** -- background daemon for port conflict detection
  - Detects port takeovers (different PID on a watched port)
  - Detects new listeners and disappeared ports
  - Desktop notifications (Linux: notify-send, macOS: osascript)
  - Log file with 1MB rotation at `~/.config/portctl/guard.log`
  - PID file with stale process cleanup
  - `start`, `stop`, `status`, `logs` subcommands
- **`portctl info <port>`** -- detailed deep-dive into a specific port
  - Full command line, process tree (parent PID chain to PID 1)
  - RSS memory, open file descriptor count
  - Network connections (established TCP)
  - Environment variables with sensitive value masking
  - Docker container details when applicable
  - Styled output with lipgloss section headers
- **`portctl version`** -- build info with `--short` and `--json` flags
- **Docker integration** -- Docker daemon communication via unix socket
  - No external Docker SDK; uses stdlib `net/http` with unix transport
  - Graceful handling: Docker not installed, not running, permission denied
  - Maps container port bindings to host ports
- **Configuration** -- `~/.config/portctl/config.yaml`
  - Scan, guard, output, kill sections with validation
  - XDG_CONFIG_HOME support
  - Default config generation with `WriteDefault()`
- **Shell completions** -- bash, zsh, fish via Cobra
- **Cross-platform** -- Linux (`/proc` parsing) and macOS (`lsof`/`ps`)
- **Parallel scanning** -- `/proc/net/tcp` and `/proc/net/tcp6` parsed concurrently; scan + Docker API call run in parallel when `--docker` is set

### Technical

- Go 1.24+, zero CGO dependencies
- golangci-lint clean with 20+ linters enabled
- Build-tagged OS-specific code (no `runtime.GOOS` checks)
- All exported types and functions have godoc comments
- GitHub Actions CI (test + lint), release (GoReleaser), CodeQL scanning

[0.1.0]: https://github.com/Cyberwex/portctl/releases/tag/v0.1.0
