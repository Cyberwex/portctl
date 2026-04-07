package killer

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockScanner struct {
	err     error
	entries []scanner.PortEntry
}

func (m *mockScanner) ScanListeningPorts(_ context.Context) ([]scanner.PortEntry, error) {
	return m.entries, m.err
}

func TestNewProcessKiller(t *testing.T) {
	s := &mockScanner{}
	k := NewProcessKiller(s)
	assert.NotNil(t, k)
	assert.Equal(t, s, k.Scanner)
	assert.Equal(t, 5*time.Second, k.GracefulTimeout)
}

func TestKillByPort_Found(t *testing.T) {
	// Start a real subprocess to kill.
	cmd := exec.Command("sleep", "60")
	require.NoError(t, cmd.Start())
	pid := cmd.Process.Pid

	s := &mockScanner{
		entries: []scanner.PortEntry{
			{Port: 9999, PID: pid, ProcessName: "sleep"},
		},
	}
	k := NewProcessKiller(s)
	err := k.KillByPort(context.Background(), 9999, true)
	require.NoError(t, err)

	// Verify the process was killed.
	_ = cmd.Wait()
}

func TestKillByPort_NotFound(t *testing.T) {
	s := &mockScanner{
		entries: []scanner.PortEntry{
			{Port: 3000, PID: 123, ProcessName: "node"},
		},
	}
	k := NewProcessKiller(s)
	err := k.KillByPort(context.Background(), 9999, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nothing listening on port 9999")
}

func TestKillByPort_ScanError(t *testing.T) {
	s := &mockScanner{err: fmt.Errorf("permission denied")}
	k := NewProcessKiller(s)
	err := k.KillByPort(context.Background(), 3000, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "scanning for port 3000")
}

func TestKillByPID_InvalidPID(t *testing.T) {
	s := &mockScanner{}
	k := NewProcessKiller(s)

	tests := []struct {
		name string
		pid  int
	}{
		{"zero", 0},
		{"negative", -1},
		{"very negative", -999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := k.KillByPID(tt.pid, false)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid PID")
		})
	}
}

func TestKillByPID_NonExistentProcess(t *testing.T) {
	s := &mockScanner{}
	k := NewProcessKiller(s)
	// Use a very high PID that almost certainly doesn't exist.
	err := k.KillByPID(4194304, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "SIGTERM")
}

func TestKillByPID_ForceKill(t *testing.T) {
	cmd := exec.Command("sleep", "60")
	require.NoError(t, cmd.Start())
	pid := cmd.Process.Pid

	s := &mockScanner{}
	k := NewProcessKiller(s)
	err := k.KillByPID(pid, true)
	require.NoError(t, err)

	_ = cmd.Wait()
}

func TestKillByPID_GracefulKill(t *testing.T) {
	cmd := exec.Command("sleep", "60")
	require.NoError(t, cmd.Start())
	pid := cmd.Process.Pid

	s := &mockScanner{}
	k := NewProcessKiller(s)
	k.GracefulTimeout = 100 * time.Millisecond
	err := k.KillByPID(pid, false)
	require.NoError(t, err)

	_ = cmd.Wait()
}

func TestFormatTarget(t *testing.T) {
	tests := []struct {
		name  string
		entry *scanner.PortEntry
		want  string
	}{
		{
			name:  "normal process",
			entry: &scanner.PortEntry{PID: 1234, ProcessName: "node", Port: 3000},
			want:  "PID 1234 (node) on port 3000",
		},
		{
			name:  "system process",
			entry: &scanner.PortEntry{PID: 0, Port: 53},
			want:  "PID 0 ([system]) on port 53",
		},
		{
			name:  "empty name with PID",
			entry: &scanner.PortEntry{PID: 999, Port: 8080},
			want:  "PID 999 () on port 8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FormatTarget(tt.entry))
		})
	}
}

func TestConfirmKill_Yes(t *testing.T) {
	entries := []scanner.PortEntry{
		{PID: 123, ProcessName: "node", Port: 3000},
	}
	var buf bytes.Buffer
	confirmed, err := ConfirmKill(strings.NewReader("y\n"), &buf, entries)
	require.NoError(t, err)
	assert.True(t, confirmed)
	assert.Contains(t, buf.String(), "PID 123 (node) on port 3000")
	assert.Contains(t, buf.String(), "Continue? [y/N]")
}

func TestConfirmKill_No(t *testing.T) {
	entries := []scanner.PortEntry{
		{PID: 123, ProcessName: "node", Port: 3000},
	}
	var buf bytes.Buffer
	confirmed, err := ConfirmKill(strings.NewReader("n\n"), &buf, entries)
	require.NoError(t, err)
	assert.False(t, confirmed)
}

func TestConfirmKill_Default(t *testing.T) {
	entries := []scanner.PortEntry{
		{PID: 123, ProcessName: "node", Port: 3000},
	}
	var buf bytes.Buffer
	confirmed, err := ConfirmKill(strings.NewReader("\n"), &buf, entries)
	require.NoError(t, err)
	assert.False(t, confirmed, "empty input should default to No")
}

func TestConfirmKill_YesFull(t *testing.T) {
	entries := []scanner.PortEntry{
		{PID: 123, ProcessName: "node", Port: 3000},
	}
	var buf bytes.Buffer
	confirmed, err := ConfirmKill(strings.NewReader("yes\n"), &buf, entries)
	require.NoError(t, err)
	assert.True(t, confirmed)
}

func TestConfirmKill_CaseInsensitive(t *testing.T) {
	entries := []scanner.PortEntry{
		{PID: 123, ProcessName: "node", Port: 3000},
	}
	var buf bytes.Buffer
	confirmed, err := ConfirmKill(strings.NewReader("Y\n"), &buf, entries)
	require.NoError(t, err)
	assert.True(t, confirmed)
}

func TestConfirmKill_MultipleEntries(t *testing.T) {
	entries := []scanner.PortEntry{
		{PID: 123, ProcessName: "node", Port: 3000},
		{PID: 456, ProcessName: "java", Port: 8080},
	}
	var buf bytes.Buffer
	confirmed, err := ConfirmKill(strings.NewReader("y\n"), &buf, entries)
	require.NoError(t, err)
	assert.True(t, confirmed)
	assert.Contains(t, buf.String(), "PID 123 (node) on port 3000")
	assert.Contains(t, buf.String(), "PID 456 (java) on port 8080")
}

func TestConfirmKill_EOF(t *testing.T) {
	entries := []scanner.PortEntry{
		{PID: 123, ProcessName: "node", Port: 3000},
	}
	var buf bytes.Buffer
	// Empty reader simulates EOF/pipe close.
	_, err := ConfirmKill(strings.NewReader(""), &buf, entries)
	assert.Error(t, err)
}

func TestConfirmKill_RandomInput(t *testing.T) {
	entries := []scanner.PortEntry{
		{PID: 123, ProcessName: "node", Port: 3000},
	}
	var buf bytes.Buffer
	confirmed, err := ConfirmKill(strings.NewReader("maybe\n"), &buf, entries)
	require.NoError(t, err)
	assert.False(t, confirmed, "unrecognized input should default to No")
}

func TestKillByPID_ForceNonExistent(t *testing.T) {
	s := &mockScanner{}
	k := NewProcessKiller(s)
	err := k.KillByPID(4194304, true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "SIGKILL")
}

// TestKillByPID_OwnProcess tests killing a process we own.
func TestKillByPID_OwnProcess(t *testing.T) {
	// Start a process, kill it, verify it exits.
	cmd := exec.Command("sleep", "60")
	require.NoError(t, cmd.Start())
	pid := cmd.Process.Pid

	s := &mockScanner{}
	k := NewProcessKiller(s)
	k.GracefulTimeout = 200 * time.Millisecond
	err := k.KillByPID(pid, false)
	require.NoError(t, err)

	// Wait for process to exit.
	_ = cmd.Wait()
}
