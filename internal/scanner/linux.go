//go:build linux

package scanner

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type linuxScanner struct{}

func newPlatformScanner() PortScanner {
	return &linuxScanner{}
}

// ScanListeningPorts parses /proc/net/tcp and /proc/net/tcp6 in parallel.
func (s *linuxScanner) ScanListeningPorts(ctx context.Context) ([]PortEntry, error) {
	type result struct {
		err     error
		entries []PortEntry
	}

	ch4 := make(chan result, 1)
	ch6 := make(chan result, 1)

	go func() {
		entries, err := s.parseProcNetTCP(ctx, "/proc/net/tcp")
		ch4 <- result{entries: entries, err: err}
	}()
	go func() {
		entries, err := s.parseProcNetTCP(ctx, "/proc/net/tcp6")
		ch6 <- result{entries: entries, err: err}
	}()

	r4 := <-ch4
	if r4.err != nil {
		return nil, fmt.Errorf("scanning listening ports: %w", r4.err)
	}

	r6 := <-ch6
	entries := r4.entries
	if r6.err == nil {
		entries = append(entries, r6.entries...)
	}

	entries = dedup(entries)
	return entries, nil
}

func (s *linuxScanner) parseProcNetTCP(ctx context.Context, path string) ([]PortEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer f.Close()

	var entries []PortEntry
	scanner := bufio.NewScanner(f)

	// Skip header line.
	scanner.Scan()

	for scanner.Scan() {
		if ctx.Err() != nil {
			return entries, ctx.Err()
		}

		line := strings.TrimSpace(scanner.Text())
		entry, ok := parseTCPLine(line)
		if !ok {
			continue
		}

		enrichFromProc(&entry)
		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return entries, fmt.Errorf("reading %s: %w", path, err)
	}

	return entries, nil
}

// parseTCPLine parses one line from /proc/net/tcp.
// Format: sl local_address rem_address st tx_queue:rx_queue tr:tm->when retrnsmt uid timeout inode
func parseTCPLine(line string) (PortEntry, bool) {
	fields := strings.Fields(line)
	if len(fields) < 10 {
		return PortEntry{}, false
	}

	// State 0A = LISTEN
	state := fields[3]
	if state != "0A" {
		return PortEntry{}, false
	}

	localAddr := fields[1]
	port, addr, err := parseHexAddr(localAddr)
	if err != nil {
		return PortEntry{}, false
	}

	uid, _ := strconv.Atoi(fields[7])
	inode, _ := strconv.ParseInt(fields[9], 10, 64)
	_ = uid

	entry := PortEntry{
		Port:      port,
		Proto:     "tcp",
		LocalAddr: addr,
		State:     "LISTEN",
	}

	// Find PID from inode.
	entry.PID = findPIDByInode(inode)

	return entry, true
}

// parseHexAddr converts a hex-encoded address:port from /proc/net/tcp.
func parseHexAddr(s string) (port uint16, addr string, err error) {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return 0, "", fmt.Errorf("invalid address format: %s", s)
	}

	portHex := parts[1]
	portNum, err := strconv.ParseUint(portHex, 16, 16)
	if err != nil {
		return 0, "", fmt.Errorf("parsing port hex %s: %w", portHex, err)
	}

	addr = hexToIP(parts[0])

	return uint16(portNum), addr, nil
}

// hexToIP converts a hex-encoded IP address to dotted notation.
func hexToIP(h string) string {
	if len(h) == 8 {
		// IPv4 in little-endian hex.
		b, err := hex.DecodeString(h)
		if err != nil || len(b) != 4 {
			return h
		}
		return fmt.Sprintf("%d.%d.%d.%d", b[3], b[2], b[1], b[0])
	}
	return h
}

// findPIDByInode searches /proc/*/fd/ for the socket inode and returns the PID.
func findPIDByInode(inode int64) int {
	if inode == 0 {
		return 0
	}

	target := fmt.Sprintf("socket:[%d]", inode)
	dirs, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}

	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}

		fdDir := filepath.Join("/proc", d.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}

		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}
			if link == target {
				return pid
			}
		}
	}
	return 0
}

// enrichFromProc populates process details from /proc/{pid}/.
func enrichFromProc(entry *PortEntry) {
	if entry.PID == 0 {
		return
	}

	pidStr := strconv.Itoa(entry.PID)
	procDir := filepath.Join("/proc", pidStr)

	// Process name from /proc/{pid}/comm.
	if comm, err := os.ReadFile(filepath.Join(procDir, "comm")); err == nil {
		entry.ProcessName = strings.TrimSpace(string(comm))
	}

	// User from /proc/{pid}/status.
	if status, err := os.Open(filepath.Join(procDir, "status")); err == nil {
		defer status.Close()
		sc := bufio.NewScanner(status)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "Uid:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					entry.User = lookupUser(fields[1])
				}
				break
			}
		}
	}

	// Start time from /proc/{pid}/stat.
	entry.StartTime = readStartTime(pidStr)
}

// readStartTime reads the process start time from /proc/{pid}/stat.
func readStartTime(pid string) time.Time {
	data, err := os.ReadFile(filepath.Join("/proc", pid, "stat"))
	if err != nil {
		return time.Time{}
	}

	// The comm field (field 2) may contain spaces and parens, so find the last ')'.
	s := string(data)
	idx := strings.LastIndex(s, ")")
	if idx < 0 || idx+2 >= len(s) {
		return time.Time{}
	}

	fields := strings.Fields(s[idx+2:])
	// Start time is field 22 in stat, but after removing first two fields
	// and the content up to ')', it is at index 19 (0-indexed).
	if len(fields) < 20 {
		return time.Time{}
	}

	startTicks, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil {
		return time.Time{}
	}

	// Read system boot time.
	bootTime := readBootTime()
	if bootTime.IsZero() {
		return time.Time{}
	}

	// Clock ticks per second — typically 100 on Linux.
	const clockTicks = 100
	return bootTime.Add(time.Duration(startTicks) * time.Second / clockTicks)
}

// readBootTime reads the system boot time from /proc/stat.
func readBootTime() time.Time {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return time.Time{}
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "btime ") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				secs, err := strconv.ParseInt(fields[1], 10, 64)
				if err == nil {
					return time.Unix(secs, 0)
				}
			}
			break
		}
	}
	return time.Time{}
}

// lookupUser returns a username for a UID by reading /etc/passwd.
func lookupUser(uidStr string) string {
	f, err := os.Open("/etc/passwd")
	if err != nil {
		return uidStr
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		parts := strings.SplitN(sc.Text(), ":", 4)
		if len(parts) >= 3 && parts[2] == uidStr {
			return parts[0]
		}
	}
	return uidStr
}

// dedup removes duplicate entries by port number, keeping the first occurrence.
func dedup(entries []PortEntry) []PortEntry {
	seen := make(map[uint16]struct{})
	result := make([]PortEntry, 0, len(entries))
	for i := range entries {
		e := &entries[i]
		if _, ok := seen[e.Port]; ok {
			continue
		}
		seen[e.Port] = struct{}{}
		result = append(result, *e)
	}
	return result
}
