package guard

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Cyberwex/portctl/internal/config"
	"github.com/Cyberwex/portctl/internal/scanner"
)

const (
	maxLogSize = 1 << 20 // 1 MB
)

// PIDPath returns the path to the guard PID file.
func PIDPath() string {
	return filepath.Join(config.Dir(), "guard.pid")
}

// LogPath returns the default log file path.
func LogPath() string {
	return filepath.Join(config.Dir(), "guard.log")
}

// WritePID writes the current process PID to the PID file.
func WritePID() error {
	if err := config.EnsureDir(); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}
	pid := os.Getpid()
	return os.WriteFile(PIDPath(), []byte(strconv.Itoa(pid)), 0o644)
}

// ReadPID reads the PID from the PID file.
func ReadPID() (int, error) {
	data, err := os.ReadFile(PIDPath())
	if err != nil {
		return 0, fmt.Errorf("reading PID file: %w", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("invalid PID in %s: %w", PIDPath(), err)
	}
	return pid, nil
}

// RemovePID removes the PID file.
func RemovePID() error {
	err := os.Remove(PIDPath())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// IsRunning checks if a guard daemon is currently running.
func IsRunning() (running bool, pid int) {
	pid, err := ReadPID()
	if err != nil {
		return false, 0
	}
	if !processAlive(pid) {
		// Stale PID file — clean it up.
		_ = RemovePID()
		return false, 0
	}
	return true, pid
}

// Stop sends SIGTERM to the running guard daemon.
func Stop() error {
	running, pid := IsRunning()
	if !running {
		return fmt.Errorf("guard is not running")
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("finding process %d: %w", pid, err)
	}
	if err := proc.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("sending SIGTERM to PID %d: %w", pid, err)
	}
	// Wait briefly for the process to exit and clean up.
	time.Sleep(500 * time.Millisecond)
	_ = RemovePID()
	return nil
}

// OpenLog opens the log file for appending, with rotation if it exceeds maxLogSize.
func OpenLog(path string) (*os.File, error) {
	if err := config.EnsureDir(); err != nil {
		return nil, fmt.Errorf("creating config directory: %w", err)
	}

	// Rotate if the file exceeds maxLogSize.
	if info, err := os.Stat(path); err == nil && info.Size() > maxLogSize {
		_ = os.Rename(path, path+".old")
	}

	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
}

// RunDaemon runs the guard daemon in the foreground. It writes its PID file,
// sets up signal handling, and starts the watcher loop. Blocks until canceled.
func RunDaemon(ctx context.Context, s scanner.PortScanner, watchPorts []uint16, interval time.Duration, notify bool) error {
	if err := WritePID(); err != nil {
		return fmt.Errorf("writing PID file: %w", err)
	}
	defer func() { _ = RemovePID() }()

	logPath := LogPath()
	logFile, err := OpenLog(logPath)
	if err != nil {
		return fmt.Errorf("opening log file: %w", err)
	}
	defer logFile.Close()

	// Also write to stderr in foreground mode.
	logWriter := io.MultiWriter(logFile, os.Stderr)

	notifier := NewNotifier(logWriter, notify)
	watcher := NewWatcher(s, watchPorts)

	// Signal handling for clean shutdown.
	ctx, cancel := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(logWriter, "[%s] guard started (PID %d, interval %s, watching %s)\n",
		timestamp, os.Getpid(), interval, formatWatchPorts(watchPorts))

	err = watcher.Run(ctx, interval, notifier.Handle)

	timestamp = time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(logWriter, "[%s] guard stopped\n", timestamp)

	if err == context.Canceled {
		return nil
	}
	return err
}

// ReadLogTail returns the last n lines of the log file.
func ReadLogTail(path string, n int) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading log: %w", err)
	}

	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) <= n {
		return lines, nil
	}
	return lines[len(lines)-n:], nil
}

func processAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// On Unix, FindProcess always succeeds. Send signal 0 to check existence.
	err = proc.Signal(syscall.Signal(0))
	return err == nil
}

func formatWatchPorts(ports []uint16) string {
	if len(ports) == 0 {
		return "all ports"
	}
	parts := make([]string, len(ports))
	for i, p := range ports {
		parts[i] = strconv.FormatUint(uint64(p), 10)
	}
	return strings.Join(parts, ", ")
}
