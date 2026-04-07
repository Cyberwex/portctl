//go:build darwin

package scanner

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type darwinScanner struct{}

func newPlatformScanner() PortScanner {
	return &darwinScanner{}
}

// ScanListeningPorts uses lsof to discover listening TCP ports on macOS.
func (s *darwinScanner) ScanListeningPorts(ctx context.Context) ([]PortEntry, error) {
	// Hardcoded arguments — never interpolate user input (security).
	cmd := exec.CommandContext(ctx, "lsof", "-iTCP", "-sTCP:LISTEN", "-nP", "-F", "pcnT")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("running lsof: %w", err)
	}

	return parseLsofOutput(string(out))
}

// ParseLsofOutput parses lsof -F output into PortEntry slices.
// Exported for testing.
func ParseLsofOutput(data string) ([]PortEntry, error) {
	return parseLsofOutput(data)
}

func parseLsofOutput(data string) ([]PortEntry, error) {
	var entries []PortEntry
	var current *PortEntry

	for _, line := range strings.Split(data, "\n") {
		if len(line) < 2 {
			continue
		}

		prefix := line[0]
		value := line[1:]

		switch prefix {
		case 'p':
			// New process.
			pid, err := strconv.Atoi(value)
			if err != nil {
				continue
			}
			entry := PortEntry{
				PID:   pid,
				Proto: "tcp",
				State: "LISTEN",
			}
			entries = append(entries, entry)
			current = &entries[len(entries)-1]

		case 'c':
			if current != nil {
				current.ProcessName = value
			}

		case 'n':
			if current != nil {
				// Format: *:PORT or HOST:PORT
				if idx := strings.LastIndex(value, ":"); idx >= 0 {
					portStr := value[idx+1:]
					port, err := strconv.ParseUint(portStr, 10, 16)
					if err == nil {
						current.Port = uint16(port)
						current.LocalAddr = value[:idx]
					}
				}
			}

		case 'T':
			// TST=LISTEN, etc.
			if current != nil && strings.HasPrefix(value, "ST=") {
				current.State = value[3:]
			}
		}
	}

	// Deduplicate — lsof may list multiple file descriptors per process/port.
	seen := make(map[uint16]struct{})
	var result []PortEntry
	for _, e := range entries {
		if e.Port == 0 {
			continue
		}
		if _, ok := seen[e.Port]; ok {
			continue
		}
		seen[e.Port] = struct{}{}
		result = append(result, e)
	}

	return result, nil
}
