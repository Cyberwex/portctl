package killer

import (
	"context"
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/Cyberwex/portctl/internal/scanner"
)

// ProcessKiller terminates processes by port or PID.
type ProcessKiller interface {
	KillByPort(ctx context.Context, port uint16, force bool) error
}

// DefaultKiller sends signals to processes. Tries SIGTERM first, then
// escalates to SIGKILL after GracefulTimeout.
type DefaultKiller struct {
	Scanner         scanner.PortScanner
	GracefulTimeout time.Duration
}

func NewProcessKiller(s scanner.PortScanner) *DefaultKiller {
	return &DefaultKiller{
		Scanner:         s,
		GracefulTimeout: 5 * time.Second,
	}
}

func (k *DefaultKiller) KillByPort(ctx context.Context, port uint16, force bool) error {
	entries, err := k.Scanner.ScanListeningPorts(ctx)
	if err != nil {
		return fmt.Errorf("scanning for port %d: %w", port, err)
	}

	var target *scanner.PortEntry
	for i := range entries {
		if entries[i].Port == port {
			target = &entries[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("nothing listening on port %d", port)
	}

	return k.killProcess(target.PID, force)
}

// KillByPID terminates a process by its PID.
func (k *DefaultKiller) KillByPID(pid int, force bool) error {
	return k.killProcess(pid, force)
}

func (k *DefaultKiller) killProcess(pid int, force bool) error {
	if pid <= 0 {
		return fmt.Errorf("invalid PID: %d", pid)
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("can't find process %d: %w", pid, err)
	}

	if force {
		if err := proc.Signal(syscall.SIGKILL); err != nil {
			return fmt.Errorf("SIGKILL failed on PID %d: %w", pid, err)
		}
		return nil
	}

	// Ask nicely first, then get mean.
	if err := proc.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("SIGTERM failed on PID %d: %w", pid, err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := proc.Wait()
		done <- err
	}()

	select {
	case <-done:
		return nil
	case <-time.After(k.GracefulTimeout):
		// Didn't exit in time — force it.
		_ = proc.Signal(syscall.SIGKILL)
		return nil
	}
}

// FormatTarget returns something like "PID 1234 (node) on port 3000".
func FormatTarget(entry *scanner.PortEntry) string {
	return fmt.Sprintf("PID %d (%s) on port %d", entry.PID, entry.DisplayName(), entry.Port)
}
