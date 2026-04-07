// Package scanner provides port and process discovery for listening TCP sockets.
package scanner

import (
	"fmt"
	"sort"
	"time"
)

// PortEntry represents a single listening TCP port and its associated process.
type PortEntry struct {
	StartTime   time.Time `json:"start_time"`
	Proto       string    `json:"proto"`
	ProcessName string    `json:"process_name"`
	User        string    `json:"user"`
	Docker      string    `json:"docker,omitempty"`
	LocalAddr   string    `json:"local_addr"`
	State       string    `json:"state"`
	CPU         float64   `json:"cpu"`
	Mem         float64   `json:"mem"`
	Port        uint16    `json:"port"`
	PID         int       `json:"pid"`
}

// DisplayName returns the process name for display purposes.
// Returns "[system]" for PID 0 entries where the kernel owns the socket.
func (e *PortEntry) DisplayName() string {
	if e.ProcessName != "" {
		return e.ProcessName
	}
	if e.PID == 0 {
		return "[system]"
	}
	return ""
}

// Uptime returns the duration since the process started listening.
func (e *PortEntry) Uptime() time.Duration {
	if e.StartTime.IsZero() {
		return 0
	}
	return time.Since(e.StartTime)
}

// UptimeString returns a human-readable uptime using the largest meaningful unit.
func (e *PortEntry) UptimeString() string {
	d := e.Uptime()
	if d == 0 {
		return "-"
	}

	totalSec := int(d.Seconds())
	if totalSec < 60 {
		return fmt.Sprintf("%ds", totalSec)
	}

	totalMin := totalSec / 60
	if totalMin < 60 {
		return fmt.Sprintf("%dm", totalMin)
	}

	totalHours := totalMin / 60
	if totalHours < 24 {
		mins := totalMin % 60
		if mins == 0 {
			return fmt.Sprintf("%dh", totalHours)
		}
		return fmt.Sprintf("%dh%dm", totalHours, mins)
	}

	days := totalHours / 24
	hours := totalHours % 24
	if hours == 0 {
		return fmt.Sprintf("%dd", days)
	}
	return fmt.Sprintf("%dd%dh", days, hours)
}

// SortByPort sorts a slice of PortEntry by port number ascending.
func SortByPort(entries []PortEntry) {
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Port < entries[j].Port
	})
}
