package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderTable_Basic(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 3000, Proto: "tcp", PID: 123, ProcessName: "node", User: "faridh", LocalAddr: "127.0.0.1", State: "LISTEN"},
		{Port: 8080, Proto: "tcp", PID: 456, ProcessName: "java", User: "root", LocalAddr: "0.0.0.0", State: "LISTEN"},
	}

	var buf bytes.Buffer
	err := RenderTable(&buf, entries, false)
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "PORT")
	assert.Contains(t, out, "PROTO")
	assert.Contains(t, out, "PID")
	assert.Contains(t, out, "PROCESS")
	assert.Contains(t, out, "USER")
	assert.Contains(t, out, "LOCAL_ADDR")
	assert.Contains(t, out, "STATE")
	assert.Contains(t, out, "UPTIME")
	assert.Contains(t, out, "3000")
	assert.Contains(t, out, "node")
	assert.Contains(t, out, "8080")
	assert.Contains(t, out, "java")
	assert.Contains(t, out, "127.0.0.1")
	assert.Contains(t, out, "0.0.0.0")
	// Should NOT contain DOCKER column.
	assert.NotContains(t, out, "DOCKER")
}

func TestRenderTable_WithDocker(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 8080, Proto: "tcp", PID: 123, ProcessName: "docker-proxy", Docker: "webapp", LocalAddr: "0.0.0.0", State: "LISTEN"},
		{Port: 3000, Proto: "tcp", PID: 456, ProcessName: "node", LocalAddr: "127.0.0.1", State: "LISTEN"},
	}

	var buf bytes.Buffer
	err := RenderTable(&buf, entries, true)
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "DOCKER")
	assert.Contains(t, out, "webapp")
	// Non-docker entry should show em dash.
	assert.Contains(t, out, "\u2014")
}

func TestRenderTable_Empty(t *testing.T) {
	var buf bytes.Buffer
	err := RenderTable(&buf, nil, false)
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "PORT")
	// Should just have header and separator, no data rows.
	lines := strings.Split(strings.TrimSpace(out), "\n")
	assert.Equal(t, 2, len(lines))
}

func TestRenderTable_DisplayName_SystemProcess(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 53, Proto: "tcp", PID: 0, State: "LISTEN"},
	}

	var buf bytes.Buffer
	err := RenderTable(&buf, entries, false)
	require.NoError(t, err)

	assert.Contains(t, buf.String(), "[system]")
}

func TestRenderTable_EmptyLocalAddr(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 80, Proto: "tcp", PID: 1, ProcessName: "nginx", State: "LISTEN"},
	}

	var buf bytes.Buffer
	err := RenderTable(&buf, entries, false)
	require.NoError(t, err)

	assert.Contains(t, buf.String(), "*")
}

func TestRenderTable_UptimeDisplayed(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 3000, Proto: "tcp", PID: 1, ProcessName: "node", State: "LISTEN", StartTime: time.Now().Add(-2 * time.Hour)},
	}

	var buf bytes.Buffer
	err := RenderTable(&buf, entries, false)
	require.NoError(t, err)

	assert.Contains(t, buf.String(), "2h")
}

func TestRenderJSON_Basic(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 3000, Proto: "tcp", PID: 123, ProcessName: "node", State: "LISTEN"},
	}

	var buf bytes.Buffer
	err := RenderJSON(&buf, entries)
	require.NoError(t, err)

	var parsed []scanner.PortEntry
	err = json.Unmarshal(buf.Bytes(), &parsed)
	require.NoError(t, err)
	require.Len(t, parsed, 1)
	assert.Equal(t, uint16(3000), parsed[0].Port)
	assert.Equal(t, "node", parsed[0].ProcessName)
}

func TestRenderJSON_Empty(t *testing.T) {
	var buf bytes.Buffer
	err := RenderJSON(&buf, nil)
	require.NoError(t, err)

	assert.Contains(t, buf.String(), "null")
}

func TestRenderJSON_MultipleEntries(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 3000, Proto: "tcp", PID: 123, ProcessName: "node"},
		{Port: 8080, Proto: "tcp", PID: 456, ProcessName: "java"},
	}

	var buf bytes.Buffer
	err := RenderJSON(&buf, entries)
	require.NoError(t, err)

	var parsed []scanner.PortEntry
	err = json.Unmarshal(buf.Bytes(), &parsed)
	require.NoError(t, err)
	assert.Len(t, parsed, 2)
}

func TestRenderJSON_DockerField(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 8080, Docker: "webapp"},
		{Port: 3000},
	}

	var buf bytes.Buffer
	err := RenderJSON(&buf, entries)
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, `"docker": "webapp"`)
	// Empty docker should be omitted (omitempty tag).
	assert.NotContains(t, out, `"docker": ""`)
}

// --- Plain output tests ---

func TestRenderPlain_Basic(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 3000, Proto: "tcp", PID: 123, ProcessName: "node", User: "faridh", LocalAddr: "127.0.0.1", State: "LISTEN"},
		{Port: 8080, Proto: "tcp", PID: 456, ProcessName: "java", User: "root", LocalAddr: "0.0.0.0", State: "LISTEN"},
	}

	var buf bytes.Buffer
	err := RenderPlain(&buf, entries)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	assert.Len(t, lines, 2)
	assert.Contains(t, lines[0], "3000")
	assert.Contains(t, lines[0], "node")
	// No header.
	assert.NotContains(t, buf.String(), "PORT")
}

func TestRenderPlain_Empty(t *testing.T) {
	var buf bytes.Buffer
	err := RenderPlain(&buf, nil)
	require.NoError(t, err)
	assert.Empty(t, buf.String())
}

func TestRenderPlain_EmptyAddr(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 80, Proto: "tcp", PID: 1},
	}

	var buf bytes.Buffer
	err := RenderPlain(&buf, entries)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "*")
}

// --- Detail output tests ---

func TestRenderPortDetail_Basic(t *testing.T) {
	entry := scanner.PortEntry{
		Port: 3000, Proto: "tcp", PID: 123, ProcessName: "node",
		User: "faridh", LocalAddr: "127.0.0.1", State: "LISTEN",
	}
	detail := &PortDetail{Entry: entry, CmdLine: "node server.js"}

	var buf bytes.Buffer
	RenderPortDetail(&buf, detail)

	out := buf.String()
	assert.Contains(t, out, "Port 3000")
	assert.Contains(t, out, "node")
	assert.Contains(t, out, "node server.js")
	assert.Contains(t, out, "127.0.0.1:3000")
	assert.Contains(t, out, "faridh")
}

func TestRenderPortDetail_Docker(t *testing.T) {
	entry := scanner.PortEntry{Port: 8080, Docker: "webapp"}
	detail := &PortDetail{Entry: entry, Docker: "webapp"}

	var buf bytes.Buffer
	RenderPortDetail(&buf, detail)

	out := buf.String()
	assert.Contains(t, out, "Docker")
	assert.Contains(t, out, "webapp")
}

func TestRenderPortDetail_ProcessTree(t *testing.T) {
	entry := scanner.PortEntry{Port: 3000, PID: 123, ProcessName: "node"}
	detail := &PortDetail{
		Entry: entry,
		ProcessTree: []ProcessTreeEntry{
			{PID: 123, Name: "node"},
			{PID: 1, Name: "systemd"},
		},
	}

	var buf bytes.Buffer
	RenderPortDetail(&buf, detail)

	out := buf.String()
	assert.Contains(t, out, "Process Tree")
	assert.Contains(t, out, "node (PID 123)")
	assert.Contains(t, out, "systemd (PID 1)")
}

func TestRenderPortDetail_Env(t *testing.T) {
	entry := scanner.PortEntry{Port: 3000, PID: 123}
	detail := &PortDetail{
		Entry: entry,
		Env:   []string{"HOME=/home/user", "DB_PASSWORD=****"},
	}

	var buf bytes.Buffer
	RenderPortDetail(&buf, detail)

	out := buf.String()
	assert.Contains(t, out, "Environment")
	assert.Contains(t, out, "HOME=/home/user")
	assert.Contains(t, out, "DB_PASSWORD=****")
}

func TestFmtAddr(t *testing.T) {
	assert.Equal(t, "127.0.0.1:3000", fmtAddr("127.0.0.1", 3000))
	assert.Equal(t, "*:80", fmtAddr("", 80))
}

func TestRenderPortDetail_RSS(t *testing.T) {
	entry := scanner.PortEntry{Port: 3000, PID: 1}
	detail := &PortDetail{Entry: entry, RSS: 52428800} // 50 MB

	var buf bytes.Buffer
	RenderPortDetail(&buf, detail)
	assert.Contains(t, buf.String(), "50.0 MB")
}

func TestRenderPortDetail_FDCount(t *testing.T) {
	entry := scanner.PortEntry{Port: 3000, PID: 1}
	detail := &PortDetail{Entry: entry, FDCount: 42}

	var buf bytes.Buffer
	RenderPortDetail(&buf, detail)
	assert.Contains(t, buf.String(), "42")
	assert.Contains(t, buf.String(), "Open FDs")
}

func TestRenderPortDetail_Connections(t *testing.T) {
	entry := scanner.PortEntry{Port: 3000, PID: 1}
	detail := &PortDetail{
		Entry: entry,
		Connections: []scanner.Connection{
			{LocalAddr: "127.0.0.1", LocalPort: 3000, RemoteAddr: "10.0.0.1", RemotePort: 45678},
		},
	}

	var buf bytes.Buffer
	RenderPortDetail(&buf, detail)
	out := buf.String()
	assert.Contains(t, out, "Network Connections")
	assert.Contains(t, out, "10.0.0.1:45678")
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		want  string
		input int64
	}{
		{want: "500 B", input: 500},
		{want: "1.0 KB", input: 1024},
		{want: "1.0 MB", input: 1048576},
		{want: "1.0 GB", input: 1073741824},
		{want: "50.0 MB", input: 52428800},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, formatBytes(tt.input))
		})
	}
}
