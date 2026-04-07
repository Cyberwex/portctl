// Package guard implements a background daemon that detects port conflicts.
package guard

import (
	"context"
	"fmt"
	"time"

	"github.com/Cyberwex/portctl/internal/scanner"
)

// Event describes a port conflict or takeover detected by the watcher.
type Event struct {
	OldProcess string
	NewProcess string
	Kind       EventKind
	Port       uint16
	OldPID     int
	NewPID     int
}

// String returns a human-readable description of the event.
func (e Event) String() string {
	switch e.Kind {
	case EventConflict:
		return fmt.Sprintf("port %d: conflict — %s (PID %d) replaced %s (PID %d)",
			e.Port, e.NewProcess, e.NewPID, e.OldProcess, e.OldPID)
	case EventNewPort:
		return fmt.Sprintf("port %d: new listener — %s (PID %d)", e.Port, e.NewProcess, e.NewPID)
	case EventPortGone:
		return fmt.Sprintf("port %d: stopped — %s (PID %d) no longer listening",
			e.Port, e.OldProcess, e.OldPID)
	default:
		return fmt.Sprintf("port %d: unknown event", e.Port)
	}
}

// EventKind classifies a watcher event.
type EventKind int

// Event kinds.
const (
	EventConflict EventKind = iota // Different PID took over a watched port.
	EventNewPort                   // New port appeared that wasn't in previous scan.
	EventPortGone                  // A watched port disappeared.
)

// portState captures the process on a port at a point in time.
type portState struct {
	process string
	pid     int
}

// Watcher polls the scanner and detects port changes between scans.
type Watcher struct {
	previous    map[uint16]portState
	Scanner     scanner.PortScanner
	WatchPorts  []uint16
	initialized bool
}

// NewWatcher creates a Watcher. If watchPorts is empty, all ports are watched.
func NewWatcher(s scanner.PortScanner, watchPorts []uint16) *Watcher {
	return &Watcher{
		Scanner:    s,
		WatchPorts: watchPorts,
		previous:   make(map[uint16]portState),
	}
}

// Poll runs one scan cycle and returns any events detected since the last poll.
func (w *Watcher) Poll(ctx context.Context) ([]Event, error) {
	entries, err := w.Scanner.ScanListeningPorts(ctx)
	if err != nil {
		return nil, fmt.Errorf("scanning ports: %w", err)
	}

	current := make(map[uint16]portState, len(entries))
	for i := range entries {
		e := &entries[i]
		if !w.isWatched(e.Port) {
			continue
		}
		current[e.Port] = portState{
			process: e.DisplayName(),
			pid:     e.PID,
		}
	}

	var events []Event

	// Detect new ports and conflicts (port takeovers).
	for port, cur := range current {
		old, existed := w.previous[port]
		if !existed {
			// Skip generating events on the very first poll — there is
			// no baseline to compare against yet.
			if w.initialized {
				events = append(events, Event{
					Kind:       EventNewPort,
					Port:       port,
					NewPID:     cur.pid,
					NewProcess: cur.process,
				})
			}
			continue
		}
		// Port existed before — check if PID changed (conflict/takeover).
		if old.pid != cur.pid {
			events = append(events, Event{
				Kind:       EventConflict,
				Port:       port,
				OldPID:     old.pid,
				OldProcess: old.process,
				NewPID:     cur.pid,
				NewProcess: cur.process,
			})
		}
	}

	// Detect ports that disappeared.
	for port, old := range w.previous {
		if _, exists := current[port]; !exists {
			events = append(events, Event{
				Kind:       EventPortGone,
				Port:       port,
				OldPID:     old.pid,
				OldProcess: old.process,
			})
		}
	}

	w.previous = current
	w.initialized = true
	return events, nil
}

// Run starts the polling loop, sending events to the handler until ctx is canceled.
func (w *Watcher) Run(ctx context.Context, interval time.Duration, handler func(Event)) error {
	// First poll to establish baseline.
	if _, err := w.Poll(ctx); err != nil {
		return fmt.Errorf("initial scan: %w", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			events, err := w.Poll(ctx)
			if err != nil {
				// Log but don't abort — transient errors are expected.
				continue
			}
			for _, ev := range events {
				handler(ev)
			}
		}
	}
}

func (w *Watcher) isWatched(port uint16) bool {
	if len(w.WatchPorts) == 0 {
		return true // Watch all ports.
	}
	for _, p := range w.WatchPorts {
		if p == port {
			return true
		}
	}
	return false
}
