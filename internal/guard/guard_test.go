package guard

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mock scanner ---

type mockScanner struct {
	err     error
	results [][]scanner.PortEntry
	call    int
}

func (m *mockScanner) ScanListeningPorts(_ context.Context) ([]scanner.PortEntry, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.call >= len(m.results) {
		return m.results[len(m.results)-1], nil
	}
	entries := m.results[m.call]
	m.call++
	return entries, nil
}

// --- Watcher tests ---

func TestWatcher_Poll_FirstPoll_NoEvents(t *testing.T) {
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			{{Port: 3000, PID: 100, ProcessName: "node"}},
		},
	}
	w := NewWatcher(s, nil)
	events, err := w.Poll(context.Background())
	require.NoError(t, err)
	assert.Empty(t, events, "first poll should not generate events")
}

func TestWatcher_Poll_EmptyBaseline_ThenNewPort(t *testing.T) {
	// Regression: when poll 1 sees zero ports and poll 2 sees a new port,
	// the NewPort event must fire. The old code checked len(w.previous) > 0
	// which was false for an empty baseline, suppressing the event.
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			// Poll 1: empty — no ports listening.
			{},
			// Poll 2: python3 starts on port 3000.
			{{Port: 3000, PID: 500, ProcessName: "python3"}},
		},
	}
	w := NewWatcher(s, nil)

	events, err := w.Poll(context.Background())
	require.NoError(t, err)
	assert.Empty(t, events, "first poll should not generate events")

	events, err = w.Poll(context.Background())
	require.NoError(t, err)
	require.Len(t, events, 1, "new port should be detected after empty baseline")
	assert.Equal(t, EventNewPort, events[0].Kind)
	assert.Equal(t, uint16(3000), events[0].Port)
	assert.Equal(t, "python3", events[0].NewProcess)
	assert.Equal(t, 500, events[0].NewPID)
}

func TestWatcher_Poll_DetectsNewPort(t *testing.T) {
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			// First poll: baseline.
			{{Port: 3000, PID: 100, ProcessName: "node"}},
			// Second poll: new port 8080 appeared.
			{
				{Port: 3000, PID: 100, ProcessName: "node"},
				{Port: 8080, PID: 200, ProcessName: "java"},
			},
		},
	}
	w := NewWatcher(s, nil)

	_, err := w.Poll(context.Background())
	require.NoError(t, err)

	events, err := w.Poll(context.Background())
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, EventNewPort, events[0].Kind)
	assert.Equal(t, uint16(8080), events[0].Port)
	assert.Equal(t, "java", events[0].NewProcess)
	assert.Equal(t, 200, events[0].NewPID)
}

func TestWatcher_Poll_DetectsConflict(t *testing.T) {
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			// Baseline.
			{{Port: 3000, PID: 100, ProcessName: "node"}},
			// Different PID on same port.
			{{Port: 3000, PID: 200, ProcessName: "deno"}},
		},
	}
	w := NewWatcher(s, nil)

	_, err := w.Poll(context.Background())
	require.NoError(t, err)

	events, err := w.Poll(context.Background())
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, EventConflict, events[0].Kind)
	assert.Equal(t, uint16(3000), events[0].Port)
	assert.Equal(t, 100, events[0].OldPID)
	assert.Equal(t, "node", events[0].OldProcess)
	assert.Equal(t, 200, events[0].NewPID)
	assert.Equal(t, "deno", events[0].NewProcess)
}

func TestWatcher_Poll_DetectsPortGone(t *testing.T) {
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			{{Port: 3000, PID: 100, ProcessName: "node"}},
			// Port disappeared.
			{},
		},
	}
	w := NewWatcher(s, nil)

	_, err := w.Poll(context.Background())
	require.NoError(t, err)

	events, err := w.Poll(context.Background())
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, EventPortGone, events[0].Kind)
	assert.Equal(t, uint16(3000), events[0].Port)
	assert.Equal(t, "node", events[0].OldProcess)
}

func TestWatcher_Poll_SamePID_NoEvent(t *testing.T) {
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			{{Port: 3000, PID: 100, ProcessName: "node"}},
			{{Port: 3000, PID: 100, ProcessName: "node"}},
		},
	}
	w := NewWatcher(s, nil)

	_, err := w.Poll(context.Background())
	require.NoError(t, err)

	events, err := w.Poll(context.Background())
	require.NoError(t, err)
	assert.Empty(t, events, "same PID should not trigger event")
}

func TestWatcher_Poll_WatchPortsFilter(t *testing.T) {
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			{
				{Port: 3000, PID: 100, ProcessName: "node"},
				{Port: 8080, PID: 200, ProcessName: "java"},
			},
			{
				{Port: 3000, PID: 999, ProcessName: "deno"},
				{Port: 8080, PID: 200, ProcessName: "java"},
			},
		},
	}
	// Only watch port 3000 — should ignore 8080 changes.
	w := NewWatcher(s, []uint16{3000})

	_, err := w.Poll(context.Background())
	require.NoError(t, err)

	events, err := w.Poll(context.Background())
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, uint16(3000), events[0].Port)
}

func TestWatcher_Poll_ScanError(t *testing.T) {
	s := &mockScanner{err: assert.AnError}
	w := NewWatcher(s, nil)
	_, err := w.Poll(context.Background())
	assert.Error(t, err)
}

func TestWatcher_Poll_MultipleEvents(t *testing.T) {
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			{
				{Port: 3000, PID: 100, ProcessName: "node"},
				{Port: 5432, PID: 300, ProcessName: "postgres"},
			},
			{
				// 3000: conflict (PID changed).
				{Port: 3000, PID: 200, ProcessName: "deno"},
				// 5432: gone.
				// 8080: new.
				{Port: 8080, PID: 400, ProcessName: "nginx"},
			},
		},
	}
	w := NewWatcher(s, nil)

	_, err := w.Poll(context.Background())
	require.NoError(t, err)

	events, err := w.Poll(context.Background())
	require.NoError(t, err)
	assert.Len(t, events, 3)

	// Collect by kind.
	kinds := make(map[EventKind]int)
	for _, ev := range events {
		kinds[ev.Kind]++
	}
	assert.Equal(t, 1, kinds[EventConflict])
	assert.Equal(t, 1, kinds[EventNewPort])
	assert.Equal(t, 1, kinds[EventPortGone])
}

func TestWatcher_Run_Cancellation(t *testing.T) {
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			{{Port: 3000, PID: 100, ProcessName: "node"}},
		},
	}
	w := NewWatcher(s, nil)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- w.Run(ctx, 50*time.Millisecond, func(_ Event) {})
	}()

	// Let it run a few ticks.
	time.Sleep(200 * time.Millisecond)
	cancel()

	err := <-done
	assert.ErrorIs(t, err, context.Canceled)
}

func TestWatcher_Run_CallsHandler(t *testing.T) {
	s := &mockScanner{
		results: [][]scanner.PortEntry{
			// Baseline (from Run's initial poll).
			{{Port: 3000, PID: 100, ProcessName: "node"}},
			// Tick poll: conflict.
			{{Port: 3000, PID: 200, ProcessName: "deno"}},
		},
	}
	w := NewWatcher(s, nil)

	ctx, cancel := context.WithCancel(context.Background())
	var received []Event

	done := make(chan error, 1)
	go func() {
		done <- w.Run(ctx, 50*time.Millisecond, func(ev Event) {
			received = append(received, ev)
			cancel()
		})
	}()

	<-done
	require.Len(t, received, 1)
	assert.Equal(t, EventConflict, received[0].Kind)
}

// --- Event string tests ---

func TestEvent_String(t *testing.T) {
	tests := []struct {
		contains string
		event    Event
	}{
		{
			event:    Event{Kind: EventConflict, Port: 3000, OldPID: 100, OldProcess: "node", NewPID: 200, NewProcess: "deno"},
			contains: "conflict",
		},
		{
			event:    Event{Kind: EventNewPort, Port: 8080, NewPID: 200, NewProcess: "java"},
			contains: "new listener",
		},
		{
			event:    Event{Kind: EventPortGone, Port: 3000, OldPID: 100, OldProcess: "node"},
			contains: "stopped",
		},
		{
			event:    Event{Kind: EventKind(99), Port: 3000},
			contains: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.contains, func(t *testing.T) {
			assert.Contains(t, tt.event.String(), tt.contains)
		})
	}
}

// --- Notifier tests ---

func TestNotifier_Handle_LogsEvent(t *testing.T) {
	var buf bytes.Buffer
	n := NewNotifier(&buf, false)
	ev := Event{Kind: EventConflict, Port: 3000, OldPID: 100, OldProcess: "node", NewPID: 200, NewProcess: "deno"}
	n.Handle(ev)

	out := buf.String()
	assert.Contains(t, out, "conflict")
	assert.Contains(t, out, "3000")
	assert.Contains(t, out, "node")
	assert.Contains(t, out, "deno")
}

func TestNotifier_Handle_NoNotify(t *testing.T) {
	var buf bytes.Buffer
	n := NewNotifier(&buf, false)
	ev := Event{Kind: EventNewPort, Port: 8080, NewPID: 200, NewProcess: "java"}
	n.Handle(ev)
	assert.Contains(t, buf.String(), "new listener")
}

// --- PID file tests ---

func TestPIDFile_Lifecycle(t *testing.T) {
	// Use a temp dir to avoid polluting real config.
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	// Write PID.
	err := WritePID()
	require.NoError(t, err)

	// Read it back.
	pid, err := ReadPID()
	require.NoError(t, err)
	assert.Equal(t, os.Getpid(), pid)

	// File should exist.
	_, err = os.Stat(filepath.Join(tmpDir, "portctl", "guard.pid"))
	assert.NoError(t, err)

	// Remove.
	err = RemovePID()
	require.NoError(t, err)

	// Should be gone.
	_, err = os.Stat(filepath.Join(tmpDir, "portctl", "guard.pid"))
	assert.True(t, os.IsNotExist(err))
}

func TestReadPID_MissingFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	_, err := ReadPID()
	assert.Error(t, err)
}

func TestReadPID_InvalidContent(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	dir := filepath.Join(tmpDir, "portctl")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "guard.pid"), []byte("notanumber"), 0o644))

	_, err := ReadPID()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid PID")
}

func TestIsRunning_StalePID(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	dir := filepath.Join(tmpDir, "portctl")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	// Write a PID that almost certainly doesn't exist.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "guard.pid"), []byte("4194304"), 0o644))

	running, _ := IsRunning()
	assert.False(t, running, "stale PID should be detected as not running")

	// PID file should have been cleaned up.
	_, err := os.Stat(filepath.Join(dir, "guard.pid"))
	assert.True(t, os.IsNotExist(err))
}

func TestRemovePID_AlreadyGone(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	err := RemovePID()
	assert.NoError(t, err, "removing non-existent PID file should not error")
}

// --- Log tests ---

func TestOpenLog_CreatesFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	logPath := filepath.Join(tmpDir, "portctl", "guard.log")
	f, err := OpenLog(logPath)
	require.NoError(t, err)
	defer f.Close()

	_, err = f.WriteString("test line\n")
	require.NoError(t, err)

	data, err := os.ReadFile(logPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "test line")
}

func TestOpenLog_RotatesLargeFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	logPath := filepath.Join(tmpDir, "portctl", "guard.log")
	require.NoError(t, os.MkdirAll(filepath.Dir(logPath), 0o755))

	// Create a file larger than maxLogSize (1MB).
	bigData := make([]byte, maxLogSize+100)
	for i := range bigData {
		bigData[i] = 'x'
	}
	require.NoError(t, os.WriteFile(logPath, bigData, 0o644))

	f, err := OpenLog(logPath)
	require.NoError(t, err)
	f.Close()

	// Old file should exist.
	_, err = os.Stat(logPath + ".old")
	assert.NoError(t, err, "rotated log should exist")

	// New log should be empty or small.
	info, err := os.Stat(logPath)
	require.NoError(t, err)
	assert.Less(t, info.Size(), int64(maxLogSize))
}

func TestReadLogTail(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "test.log")

	content := "line1\nline2\nline3\nline4\nline5\n"
	require.NoError(t, os.WriteFile(logPath, []byte(content), 0o644))

	lines, err := ReadLogTail(logPath, 3)
	require.NoError(t, err)
	assert.Len(t, lines, 3)
	assert.Equal(t, "line3", lines[0])
	assert.Equal(t, "line5", lines[2])
}

func TestReadLogTail_FewerLines(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "test.log")

	require.NoError(t, os.WriteFile(logPath, []byte("line1\nline2\n"), 0o644))

	lines, err := ReadLogTail(logPath, 50)
	require.NoError(t, err)
	assert.Len(t, lines, 2)
}

func TestReadLogTail_MissingFile(t *testing.T) {
	lines, err := ReadLogTail("/tmp/nonexistent_portctl_log", 10)
	require.NoError(t, err)
	assert.Nil(t, lines)
}

// --- Helper tests ---

func TestFormatWatchPorts(t *testing.T) {
	assert.Equal(t, "all ports", formatWatchPorts(nil))
	assert.Equal(t, "3000", formatWatchPorts([]uint16{3000}))
	assert.Equal(t, "3000, 8080", formatWatchPorts([]uint16{3000, 8080}))
}

func TestIsWatched(t *testing.T) {
	w := NewWatcher(nil, nil)
	assert.True(t, w.isWatched(3000), "empty watch list should watch all")

	w2 := NewWatcher(nil, []uint16{3000, 8080})
	assert.True(t, w2.isWatched(3000))
	assert.True(t, w2.isWatched(8080))
	assert.False(t, w2.isWatched(5432))
}

func TestProcessAlive(t *testing.T) {
	// Current process should be alive.
	assert.True(t, processAlive(os.Getpid()))
	// Very high PID should not be alive.
	assert.False(t, processAlive(4194304))
}

func TestProcessAlive_InvalidPID(t *testing.T) {
	assert.False(t, processAlive(-1))
}

func TestNewWatcher(t *testing.T) {
	s := &mockScanner{results: [][]scanner.PortEntry{{}}}
	w := NewWatcher(s, []uint16{3000})
	assert.NotNil(t, w)
	assert.Equal(t, []uint16{3000}, w.WatchPorts)
	assert.NotNil(t, w.previous)
}

// --- Guard command helper tests ---

func TestParseGuardPorts(t *testing.T) {
	// This tests the unexported function in cmd package, so we test
	// the equivalent logic here.
	tests := []struct {
		input string
		want  int
	}{
		{"", 0},
		{"3000", 1},
		{"3000,8080,5432", 3},
		{"3000, 8080", 2},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			ports := parsePortString(tt.input)
			assert.Len(t, ports, tt.want)
		})
	}
}

// parsePortString mirrors the cmd/portctl parseGuardPorts for testing.
func parsePortString(s string) []uint16 {
	if s == "" {
		return nil
	}
	parts := splitTrimmed(s, ",")
	ports := make([]uint16, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.ParseUint(p, 10, 16)
		if err != nil {
			continue
		}
		ports = append(ports, uint16(n))
	}
	return ports
}

func splitTrimmed(s, sep string) []string {
	var result []string
	for _, part := range splitString(s, sep) {
		trimmed := trimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func splitString(s, sep string) []string {
	var result []string
	for {
		i := indexOf(s, sep)
		if i < 0 {
			result = append(result, s)
			break
		}
		result = append(result, s[:i])
		s = s[i+len(sep):]
	}
	return result
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func trimSpace(s string) string {
	start := 0
	for start < len(s) && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	end := len(s)
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}
