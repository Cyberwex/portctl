package scanner

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
		{name: "zero returns dash", entry: PortEntry{}, want: "-"},
		{name: "seconds", entry: PortEntry{StartTime: now.Add(-30 * time.Second)}, want: "30s"},
		{name: "minutes", entry: PortEntry{StartTime: now.Add(-5 * time.Minute)}, want: "5m"},
		{name: "hours and minutes", entry: PortEntry{StartTime: now.Add(-2*time.Hour - 15*time.Minute)}, want: "2h15m"},
		{name: "exact hours", entry: PortEntry{StartTime: now.Add(-3 * time.Hour)}, want: "3h"},
		{name: "days", entry: PortEntry{StartTime: now.Add(-27 * 24 * time.Hour)}, want: "27d"},
		{name: "days and hours", entry: PortEntry{StartTime: now.Add(-2*24*time.Hour - 5*time.Hour)}, want: "2d5h"},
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
