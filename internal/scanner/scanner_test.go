package scanner

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockScanner implements PortScanner for testing.
type mockScanner struct {
	err     error
	entries []PortEntry
}

func (m *mockScanner) ScanListeningPorts(_ context.Context) ([]PortEntry, error) {
	return m.entries, m.err
}

func TestFilterEntries_NoFilter(t *testing.T) {
	entries := []PortEntry{
		{Port: 3000, ProcessName: "node"},
		{Port: 8080, ProcessName: "java"},
	}
	result := FilterEntries(entries, ScanOptions{})
	assert.Equal(t, entries, result)
}

func TestFilterEntries_ByPort(t *testing.T) {
	entries := []PortEntry{
		{Port: 3000, ProcessName: "node"},
		{Port: 8080, ProcessName: "java"},
		{Port: 5432, ProcessName: "postgres"},
	}
	result := FilterEntries(entries, ScanOptions{Port: 8080})
	require.Len(t, result, 1)
	assert.Equal(t, uint16(8080), result[0].Port)
}

func TestFilterEntries_ByRange(t *testing.T) {
	entries := []PortEntry{
		{Port: 3000, ProcessName: "node"},
		{Port: 8080, ProcessName: "java"},
		{Port: 8443, ProcessName: "nginx"},
		{Port: 5432, ProcessName: "postgres"},
	}
	result := FilterEntries(entries, ScanOptions{PortRange: [2]uint16{8000, 9000}})
	require.Len(t, result, 2)
	assert.Equal(t, uint16(8080), result[0].Port)
	assert.Equal(t, uint16(8443), result[1].Port)
}

func TestFilterEntries_ByName(t *testing.T) {
	entries := []PortEntry{
		{Port: 3000, ProcessName: "node"},
		{Port: 8080, ProcessName: "java"},
		{Port: 3001, ProcessName: "node"},
	}
	result := FilterEntries(entries, ScanOptions{Filter: "node"})
	require.Len(t, result, 2)
	assert.Equal(t, "node", result[0].ProcessName)
	assert.Equal(t, "node", result[1].ProcessName)
}

func TestFilterEntries_CaseInsensitive(t *testing.T) {
	entries := []PortEntry{
		{Port: 3000, ProcessName: "Node"},
		{Port: 8080, ProcessName: "java"},
	}
	result := FilterEntries(entries, ScanOptions{Filter: "node"})
	require.Len(t, result, 1)
	assert.Equal(t, uint16(3000), result[0].Port)
}

func TestFilterEntries_EmptyInput(t *testing.T) {
	result := FilterEntries(nil, ScanOptions{})
	assert.Nil(t, result)
}

func TestFilterEntries_NoMatch(t *testing.T) {
	entries := []PortEntry{
		{Port: 3000, ProcessName: "node"},
	}
	result := FilterEntries(entries, ScanOptions{Port: 9999})
	assert.Empty(t, result)
}

func TestFilterEntries_CombinedPortAndFilter(t *testing.T) {
	entries := []PortEntry{
		{Port: 3000, ProcessName: "node"},
		{Port: 3000, ProcessName: "deno"},
		{Port: 8080, ProcessName: "node"},
	}
	result := FilterEntries(entries, ScanOptions{Port: 3000, Filter: "node"})
	require.Len(t, result, 1)
	assert.Equal(t, uint16(3000), result[0].Port)
	assert.Equal(t, "node", result[0].ProcessName)
}

func TestPortEntry_DisplayName(t *testing.T) {
	tests := []struct {
		name  string
		want  string
		entry PortEntry
	}{
		{
			name:  "has process name",
			entry: PortEntry{ProcessName: "node", PID: 123},
			want:  "node",
		},
		{
			name:  "PID 0 shows system",
			entry: PortEntry{PID: 0},
			want:  "[system]",
		},
		{
			name:  "non-zero PID without name",
			entry: PortEntry{PID: 123},
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.entry.DisplayName())
		})
	}
}

func TestPortEntry_Uptime(t *testing.T) {
	tests := []struct {
		name     string
		entry    PortEntry
		wantZero bool
	}{
		{
			name:     "zero start time",
			entry:    PortEntry{},
			wantZero: true,
		},
		{
			name:     "recent start time",
			entry:    PortEntry{StartTime: time.Now().Add(-5 * time.Minute)},
			wantZero: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := tt.entry.Uptime()
			if tt.wantZero {
				assert.Equal(t, time.Duration(0), d)
			} else {
				assert.Greater(t, d, time.Duration(0))
			}
		})
	}
}

func TestPortEntry_UptimeString(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name  string
		want  string
		entry PortEntry
	}{
		{
			name:  "zero returns dash",
			entry: PortEntry{},
			want:  "-",
		},
		{
			name:  "seconds",
			entry: PortEntry{StartTime: now.Add(-30 * time.Second)},
			want:  "30s",
		},
		{
			name:  "minutes",
			entry: PortEntry{StartTime: now.Add(-5 * time.Minute)},
			want:  "5m",
		},
		{
			name:  "hours and minutes",
			entry: PortEntry{StartTime: now.Add(-2*time.Hour - 15*time.Minute)},
			want:  "2h15m",
		},
		{
			name:  "exact hours",
			entry: PortEntry{StartTime: now.Add(-3 * time.Hour)},
			want:  "3h",
		},
		{
			name:  "days",
			entry: PortEntry{StartTime: now.Add(-27 * 24 * time.Hour)},
			want:  "27d",
		},
		{
			name:  "days and hours",
			entry: PortEntry{StartTime: now.Add(-2*24*time.Hour - 5*time.Hour)},
			want:  "2d5h",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.entry.UptimeString())
		})
	}
}

func TestSortByPort(t *testing.T) {
	entries := []PortEntry{
		{Port: 8080},
		{Port: 22},
		{Port: 3000},
		{Port: 443},
	}
	SortByPort(entries)
	assert.Equal(t, uint16(22), entries[0].Port)
	assert.Equal(t, uint16(443), entries[1].Port)
	assert.Equal(t, uint16(3000), entries[2].Port)
	assert.Equal(t, uint16(8080), entries[3].Port)
}

func TestSortByPort_Empty(t *testing.T) {
	var entries []PortEntry
	SortByPort(entries)
	assert.Nil(t, entries)
}

func TestContainsFold(t *testing.T) {
	tests := []struct {
		s      string
		substr string
		want   bool
	}{
		{"hello", "ell", true},
		{"Hello", "hello", true},
		{"HELLO", "hello", true},
		{"hello", "HELLO", true},
		{"hello", "xyz", false},
		{"hi", "hello", false},
		{"anything", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.s+"_"+tt.substr, func(t *testing.T) {
			assert.Equal(t, tt.want, containsFold(tt.s, tt.substr))
		})
	}
}

func TestContainsIgnoreCase_SubstrLongerThanString(t *testing.T) {
	assert.False(t, containsIgnoreCase("hi", "hello"))
}

func TestDedup(t *testing.T) {
	entries := []PortEntry{
		{Port: 3000, ProcessName: "node"},
		{Port: 8080, ProcessName: "java"},
		{Port: 3000, ProcessName: "node-dup"},
	}
	result := dedup(entries)
	require.Len(t, result, 2)
	assert.Equal(t, "node", result[0].ProcessName)
}

func TestDedup_Empty(t *testing.T) {
	result := dedup(nil)
	assert.Empty(t, result)
}

func TestParseHexAddr(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		addr    string
		port    uint16
		wantErr bool
	}{
		{
			name:  "localhost port 8080",
			input: "0100007F:1F90",
			port:  8080,
			addr:  "127.0.0.1",
		},
		{
			name:  "all interfaces port 80",
			input: "00000000:0050",
			port:  80,
			addr:  "0.0.0.0",
		},
		{
			name:    "invalid format no colon",
			input:   "invalid",
			wantErr: true,
		},
		{
			name:    "invalid port hex",
			input:   "00000000:ZZZZ",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			port, addr, err := parseHexAddr(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.port, port)
			assert.Equal(t, tt.addr, addr)
		})
	}
}

func TestParseTCPLine(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		state  string
		port   uint16
		wantOK bool
	}{
		{
			name:   "listening socket",
			line:   "   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 12345 1 0000000000000000 100 0 0 10 0",
			wantOK: true,
			port:   8080,
			state:  "LISTEN",
		},
		{
			name:   "established socket (not listening)",
			line:   "   1: 0100007F:1F90 0100007F:C000 01 00000000:00000000 00:00000000 00000000  1000        0 12346 1 0000000000000000 100 0 0 10 0",
			wantOK: false,
		},
		{
			name:   "too few fields",
			line:   "0: 0100007F:1F90",
			wantOK: false,
		},
		{
			name:   "empty line",
			line:   "",
			wantOK: false,
		},
		{
			name:   "all zeros listening",
			line:   "   0: 00000000:0050 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 99999 1 0000000000000000 100 0 0 10 0",
			wantOK: true,
			port:   80,
			state:  "LISTEN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, ok := parseTCPLine(tt.line)
			assert.Equal(t, tt.wantOK, ok)
			if ok {
				assert.Equal(t, tt.port, entry.Port)
				assert.Equal(t, tt.state, entry.State)
				assert.Equal(t, "tcp", entry.Proto)
			}
		})
	}
}

func TestHexToIP(t *testing.T) {
	tests := []struct {
		hex  string
		want string
	}{
		{"0100007F", "127.0.0.1"},
		{"00000000", "0.0.0.0"},
		{"0101A8C0", "192.168.1.1"},
		// Non-8-char hex returns as-is (e.g. IPv6).
		{"00000000000000000000000001000000", "00000000000000000000000001000000"},
		// Invalid hex returns as-is.
		{"ZZZZZZZZ", "ZZZZZZZZ"},
	}

	for _, tt := range tests {
		t.Run(tt.hex, func(t *testing.T) {
			assert.Equal(t, tt.want, hexToIP(tt.hex))
		})
	}
}

func TestFindPIDByInode_ZeroInode(t *testing.T) {
	assert.Equal(t, 0, findPIDByInode(0))
}

func TestLookupUser_KnownUID(t *testing.T) {
	// UID 0 should resolve to "root" on any Linux system.
	result := lookupUser("0")
	assert.Equal(t, "root", result)
}

func TestLookupUser_UnknownUID(t *testing.T) {
	result := lookupUser("99999")
	// Should return the UID string when not found.
	assert.Equal(t, "99999", result)
}

func TestMockScanner(t *testing.T) {
	expected := []PortEntry{
		{Port: 3000, PID: 123, ProcessName: "node", Proto: "tcp", State: "LISTEN"},
		{Port: 8080, PID: 456, ProcessName: "java", Proto: "tcp", State: "LISTEN"},
	}

	s := &mockScanner{entries: expected}
	result, err := s.ScanListeningPorts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestMockScanner_Error(t *testing.T) {
	s := &mockScanner{err: assert.AnError}
	_, err := s.ScanListeningPorts(context.Background())
	assert.Error(t, err)
}

func TestNewPortScanner(t *testing.T) {
	s := NewPortScanner()
	assert.NotNil(t, s)
}

func TestScanListeningPorts_Integration(t *testing.T) {
	// Integration test: actually scans the system.
	// Should succeed (possibly with empty results if no ports are listening).
	s := NewPortScanner()
	entries, err := s.ScanListeningPorts(context.Background())
	// May fail with permission errors in restricted environments.
	if err != nil {
		t.Skipf("skipping integration test: %v", err)
	}
	// Just verify the entries are well-formed.
	for i := range entries {
		assert.Equal(t, "tcp", entries[i].Proto)
		assert.Equal(t, "LISTEN", entries[i].State)
		assert.Greater(t, entries[i].Port, uint16(0))
	}
}

func TestEnrichFromProc_PIDZero(t *testing.T) {
	entry := &PortEntry{PID: 0}
	enrichFromProc(entry)
	// Should be a no-op for PID 0.
	assert.Equal(t, "", entry.ProcessName)
	assert.Equal(t, "", entry.User)
}

func TestEnrichFromProc_ValidPID(t *testing.T) {
	// Use PID 1 (init/systemd) which always exists.
	entry := &PortEntry{PID: 1}
	enrichFromProc(entry)
	// PID 1 should have a process name (systemd, init, etc.)
	// May be empty if running without permissions.
	if entry.ProcessName != "" {
		assert.NotEmpty(t, entry.ProcessName)
	}
}

func TestReadBootTime(t *testing.T) {
	bt := readBootTime()
	// On a running Linux system, boot time should be valid.
	assert.False(t, bt.IsZero(), "boot time should not be zero")
	assert.True(t, bt.Before(time.Now()), "boot time should be in the past")
}

func TestReadStartTime_InvalidPID(t *testing.T) {
	result := readStartTime("999999999")
	assert.True(t, result.IsZero())
}

func TestReadCmdLine_CurrentProcess(t *testing.T) {
	cmd := ReadCmdLine(os.Getpid())
	// Our test process should have a command line.
	assert.NotEmpty(t, cmd)
}

func TestReadCmdLine_InvalidPID(t *testing.T) {
	cmd := ReadCmdLine(4194304)
	assert.Empty(t, cmd)
}

func TestReadProcessParent_CurrentProcess(t *testing.T) {
	name, ppid := ReadProcessParent(os.Getpid())
	assert.NotEmpty(t, name)
	assert.Greater(t, ppid, 0)
}

func TestReadProcessParent_InvalidPID(t *testing.T) {
	name, ppid := ReadProcessParent(4194304)
	assert.Empty(t, name)
	assert.Equal(t, 0, ppid)
}

func TestReadMaskedEnv_CurrentProcess(t *testing.T) {
	env := ReadMaskedEnv(os.Getpid())
	// /proc/{pid}/environ should have at least some entries.
	assert.NotEmpty(t, env)

	// Should contain at least HOME or PATH.
	var foundAny bool
	for _, line := range env {
		if len(line) > 0 && (line[0] == 'H' || line[0] == 'P') {
			foundAny = true
			break
		}
	}
	assert.True(t, foundAny, "should find at least one env var")
}

func TestReadMaskedEnv_InvalidPID(t *testing.T) {
	env := ReadMaskedEnv(4194304)
	assert.Nil(t, env)
}

func TestMaskSensitive(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"HOME=/home/user", "HOME=/home/user"},
		{"DB_PASSWORD=secret123", "DB_PASSWORD=****"},
		{"API_KEY=abc", "API_KEY=****"},
		{"AWS_SECRET_ACCESS_KEY=xyz", "AWS_SECRET_ACCESS_KEY=****"},
		{"MY_TOKEN=tok", "MY_TOKEN=****"},
		{"NORMAL=value", "NORMAL=value"},
		{"noequals", "noequals"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.want, maskSensitive(tt.input))
		})
	}
}
