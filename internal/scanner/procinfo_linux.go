//go:build linux

package scanner

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// sensitiveKeys are environment variable name patterns that should be masked.
var sensitiveKeys = []string{
	"PASSWORD", "SECRET", "TOKEN", "KEY", "CREDENTIAL", "AUTH",
	"PRIVATE", "API_KEY", "APIKEY", "ACCESS_KEY",
}

// ReadCmdLine reads the full command line for a process from /proc/{pid}/cmdline.
func ReadCmdLine(pid int) string {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "cmdline"))
	if err != nil {
		return ""
	}
	// cmdline is null-delimited.
	for i, b := range data {
		if b == 0 {
			data[i] = ' '
		}
	}
	return strings.TrimSpace(string(data))
}

// ReadProcessParent returns the process name and parent PID for a given PID.
func ReadProcessParent(pid int) (name string, ppid int) {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "status"))
	if err != nil {
		return "", 0
	}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "Name:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				name = fields[1]
			}
		}
		if strings.HasPrefix(line, "PPid:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				ppid, _ = strconv.Atoi(fields[1])
			}
		}
	}
	return name, ppid
}

// ReadMaskedEnv reads environment variables for a process, masking sensitive values.
func ReadMaskedEnv(pid int) []string {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "environ"))
	if err != nil {
		return nil
	}
	// environ is null-delimited.
	parts := strings.Split(string(data), "\x00")

	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		result = append(result, maskSensitive(p))
	}
	return result
}

// ReadFDCount returns the number of open file descriptors for a process.
func ReadFDCount(pid int) int {
	entries, err := os.ReadDir(filepath.Join("/proc", strconv.Itoa(pid), "fd"))
	if err != nil {
		return -1
	}
	return len(entries)
}

// ReadRSS returns the resident set size in bytes from /proc/{pid}/status.
func ReadRSS(pid int) int64 {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "status"))
	if err != nil {
		return -1
	}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				kb, err := strconv.ParseInt(fields[1], 10, 64)
				if err != nil {
					return -1
				}
				return kb * 1024 // Convert kB to bytes.
			}
		}
	}
	return -1
}

// Connection represents an established TCP connection for a process.
type Connection struct {
	LocalAddr  string
	RemoteAddr string
	LocalPort  uint16
	RemotePort uint16
}

// ReadConnections returns established TCP connections for a process by reading
// /proc/{pid}/net/tcp and filtering by the process's socket inodes.
func ReadConnections(pid int) []Connection {
	// Collect inodes owned by this process.
	inodes := readSocketInodes(pid)
	if len(inodes) == 0 {
		return nil
	}

	// Parse /proc/{pid}/net/tcp for ESTABLISHED connections.
	path := filepath.Join("/proc", strconv.Itoa(pid), "net", "tcp")
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var conns []Connection
	sc := bufio.NewScanner(f)
	sc.Scan() // Skip header.

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}

		// State 01 = ESTABLISHED
		if fields[3] != "01" {
			continue
		}

		inode, _ := strconv.ParseInt(fields[9], 10, 64)
		if _, ok := inodes[inode]; !ok {
			continue
		}

		lPort, lAddr, err := parseHexAddrForConn(fields[1])
		if err != nil {
			continue
		}
		rPort, rAddr, err := parseHexAddrForConn(fields[2])
		if err != nil {
			continue
		}

		conns = append(conns, Connection{
			LocalAddr:  lAddr,
			LocalPort:  lPort,
			RemoteAddr: rAddr,
			RemotePort: rPort,
		})
	}

	return conns
}

func readSocketInodes(pid int) map[int64]struct{} {
	fdDir := filepath.Join("/proc", strconv.Itoa(pid), "fd")
	fds, err := os.ReadDir(fdDir)
	if err != nil {
		return nil
	}

	inodes := make(map[int64]struct{})
	for _, fd := range fds {
		link, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
		if err != nil {
			continue
		}
		if strings.HasPrefix(link, "socket:[") && strings.HasSuffix(link, "]") {
			inodeStr := link[8 : len(link)-1]
			if inode, err := strconv.ParseInt(inodeStr, 10, 64); err == nil {
				inodes[inode] = struct{}{}
			}
		}
	}
	return inodes
}

func parseHexAddrForConn(s string) (port uint16, addr string, err error) {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return 0, "", fmt.Errorf("invalid address: %s", s)
	}

	portNum, err := strconv.ParseUint(parts[1], 16, 16)
	if err != nil {
		return 0, "", err
	}

	addr = hexToIPForConn(parts[0])

	return uint16(portNum), addr, nil
}

func hexToIPForConn(h string) string {
	if len(h) == 8 {
		b, err := hex.DecodeString(h)
		if err != nil || len(b) != 4 {
			return h
		}
		return fmt.Sprintf("%d.%d.%d.%d", b[3], b[2], b[1], b[0])
	}
	return h
}

func maskSensitive(envLine string) string {
	eqIdx := strings.IndexByte(envLine, '=')
	if eqIdx < 0 {
		return envLine
	}
	key := strings.ToUpper(envLine[:eqIdx])
	for _, s := range sensitiveKeys {
		if strings.Contains(key, s) {
			return envLine[:eqIdx+1] + "****"
		}
	}
	return envLine
}
