package scanner

import "context"

// PortScanner discovers listening TCP ports and their associated processes.
type PortScanner interface {
	// ScanListeningPorts returns all listening TCP ports on the system.
	ScanListeningPorts(ctx context.Context) ([]PortEntry, error)
}

// ScanOptions configures port scanning behavior.
type ScanOptions struct {
	Filter    string
	PortRange [2]uint16
	Port      uint16
}

// NewPortScanner returns a platform-specific PortScanner implementation.
func NewPortScanner() PortScanner {
	return newPlatformScanner()
}

// FilterEntries filters port entries based on the given options.
func FilterEntries(entries []PortEntry, opts ScanOptions) []PortEntry {
	if opts.Port == 0 && opts.PortRange == [2]uint16{} && opts.Filter == "" {
		return entries
	}

	filtered := make([]PortEntry, 0, len(entries))
	for i := range entries {
		e := &entries[i]
		if opts.Port != 0 && e.Port != opts.Port {
			continue
		}
		if opts.PortRange != [2]uint16{} && (e.Port < opts.PortRange[0] || e.Port > opts.PortRange[1]) {
			continue
		}
		if opts.Filter != "" && !containsIgnoreCase(e.ProcessName, opts.Filter) {
			continue
		}
		filtered = append(filtered, *e)
	}
	return filtered
}

func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) && containsFold(s, substr)
}

func containsFold(s, substr string) bool {
	if substr == "" {
		return true
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if equalFold(s[i:i+len(substr)], substr) {
			return true
		}
	}
	return false
}

func equalFold(a, b string) bool {
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
