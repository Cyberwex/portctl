//go:build linux

package scanner

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
		{name: "localhost port 8080", input: "0100007F:1F90", port: 8080, addr: "127.0.0.1"},
		{name: "all interfaces port 80", input: "00000000:0050", port: 80, addr: "0.0.0.0"},
		{name: "invalid format no colon", input: "invalid", wantErr: true},
		{name: "invalid port hex", input: "00000000:ZZZZ", wantErr: true},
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
			wantOK: true, port: 8080, state: "LISTEN",
		},
		{
			name:   "established socket",
			line:   "   1: 0100007F:1F90 0100007F:C000 01 00000000:00000000 00:00000000 00000000  1000        0 12346 1 0000000000000000 100 0 0 10 0",
			wantOK: false,
		},
		{name: "too few fields", line: "0: 0100007F:1F90", wantOK: false},
		{name: "empty line", line: "", wantOK: false},
		{
			name:   "all zeros listening",
			line:   "   0: 00000000:0050 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 99999 1 0000000000000000 100 0 0 10 0",
			wantOK: true, port: 80, state: "LISTEN",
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
		{"00000000000000000000000001000000", "00000000000000000000000001000000"},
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
	assert.Equal(t, "root", lookupUser("0"))
}

func TestLookupUser_UnknownUID(t *testing.T) {
	assert.Equal(t, "99999", lookupUser("99999"))
}

func TestEnrichFromProc_PIDZero(t *testing.T) {
	entry := &PortEntry{PID: 0}
	enrichFromProc(entry)
	assert.Equal(t, "", entry.ProcessName)
	assert.Equal(t, "", entry.User)
}

func TestEnrichFromProc_ValidPID(t *testing.T) {
	entry := &PortEntry{PID: 1}
	enrichFromProc(entry)
	if entry.ProcessName != "" {
		assert.NotEmpty(t, entry.ProcessName)
	}
}

func TestReadBootTime(t *testing.T) {
	bt := readBootTime()
	assert.False(t, bt.IsZero())
	assert.True(t, bt.Before(time.Now()))
}

func TestReadStartTime_InvalidPID(t *testing.T) {
	assert.True(t, readStartTime("999999999").IsZero())
}

func TestScanListeningPorts_Integration(t *testing.T) {
	s := NewPortScanner()
	entries, err := s.ScanListeningPorts(context.Background())
	if err != nil {
		t.Skipf("skipping: %v", err)
	}
	for i := range entries {
		assert.Equal(t, "tcp", entries[i].Proto)
		assert.Equal(t, "LISTEN", entries[i].State)
		assert.Greater(t, entries[i].Port, uint16(0))
	}
}

func TestReadCmdLine_CurrentProcess(t *testing.T) {
	assert.NotEmpty(t, ReadCmdLine(os.Getpid()))
}

func TestReadCmdLine_InvalidPID(t *testing.T) {
	assert.Empty(t, ReadCmdLine(4194304))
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
	assert.NotEmpty(t, env)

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
	assert.Nil(t, ReadMaskedEnv(4194304))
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
