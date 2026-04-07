//go:build darwin

package scanner

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Connection represents an established TCP connection for a process.
type Connection struct {
	LocalAddr  string
	RemoteAddr string
	LocalPort  uint16
	RemotePort uint16
}

// ReadCmdLine reads the full command line for a process via ps on macOS.
func ReadCmdLine(pid int) string {
	out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "command=").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ReadProcessParent returns the process name and parent PID via ps on macOS.
func ReadProcessParent(pid int) (name string, ppid int) {
	out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "comm=,ppid=").Output()
	if err != nil {
		return "", 0
	}
	fields := strings.Fields(strings.TrimSpace(string(out)))
	if len(fields) < 2 {
		return "", 0
	}
	name = fields[0]
	ppid, _ = strconv.Atoi(fields[1])
	return name, ppid
}

// ReadMaskedEnv reads environment variables for a process via ps on macOS.
// Returns nil if not accessible (SIP restrictions).
func ReadMaskedEnv(pid int) []string {
	out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-E", "-o", "command=").Output()
	if err != nil {
		return nil
	}
	// ps -E appends env vars after the command; split on spaces and filter for KEY=VALUE.
	parts := strings.Fields(string(out))
	var env []string
	for _, p := range parts {
		if strings.Contains(p, "=") {
			env = append(env, maskSensitive(p))
		}
	}
	return env
}

// ReadFDCount returns the number of open file descriptors for a process via lsof.
func ReadFDCount(pid int) int {
	out, err := exec.Command("lsof", "-p", strconv.Itoa(pid), "-F", "f").Output()
	if err != nil {
		return -1
	}
	count := 0
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "f") {
			count++
		}
	}
	return count
}

// ReadRSS returns the resident set size in bytes via ps on macOS.
func ReadRSS(pid int) int64 {
	out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "rss=").Output()
	if err != nil {
		return -1
	}
	kb, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return -1
	}
	return kb * 1024
}

// ReadConnections returns established TCP connections for a process via lsof.
func ReadConnections(pid int) []Connection {
	out, err := exec.Command("lsof", "-p", strconv.Itoa(pid), "-i", "TCP", "-sTCP:ESTABLISHED", "-nP", "-F", "n").Output()
	if err != nil {
		return nil
	}

	var conns []Connection
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.HasPrefix(line, "n") {
			continue
		}
		addr := line[1:]
		// Format: local->remote
		parts := strings.SplitN(addr, "->", 2)
		if len(parts) != 2 {
			continue
		}
		lAddr, lPort := splitAddrPort(parts[0])
		rAddr, rPort := splitAddrPort(parts[1])
		conns = append(conns, Connection{
			LocalAddr:  lAddr,
			LocalPort:  lPort,
			RemoteAddr: rAddr,
			RemotePort: rPort,
		})
	}
	return conns
}

func splitAddrPort(s string) (string, uint16) {
	idx := strings.LastIndex(s, ":")
	if idx < 0 {
		return s, 0
	}
	port, _ := strconv.ParseUint(s[idx+1:], 10, 16)
	return s[:idx], uint16(port)
}

func maskSensitive(envLine string) string {
	eqIdx := strings.IndexByte(envLine, '=')
	if eqIdx < 0 {
		return envLine
	}
	key := strings.ToUpper(envLine[:eqIdx])
	sensitiveKeys := []string{
		"PASSWORD", "SECRET", "TOKEN", "KEY", "CREDENTIAL", "AUTH",
		"PRIVATE", "API_KEY", "APIKEY", "ACCESS_KEY",
	}
	for _, sk := range sensitiveKeys {
		if strings.Contains(key, sk) {
			return fmt.Sprintf("%s=****", envLine[:eqIdx])
		}
	}
	return envLine
}
