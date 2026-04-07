package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/charmbracelet/lipgloss"
)

// Style definitions for the info command.
var (
	infoAccent = lipgloss.AdaptiveColor{Light: "#7C3AED", Dark: "#A78BFA"}
	infoSubtle = lipgloss.AdaptiveColor{Light: "#9CA3AF", Dark: "#6B7280"}
	infoDocker = lipgloss.AdaptiveColor{Light: "#2563EB", Dark: "#60A5FA"}

	sectionStyle = lipgloss.NewStyle().
			Foreground(infoAccent).
			Bold(true)

	labelStyle = lipgloss.NewStyle().
			Foreground(infoSubtle).
			Width(16)

	valueStyle = lipgloss.NewStyle()

	dockerLabelStyle = lipgloss.NewStyle().
				Foreground(infoDocker).
				Bold(true)

	separatorStyle = lipgloss.NewStyle().
			Foreground(infoSubtle)
)

// PortDetail holds expanded information about a port for the info command.
type PortDetail struct {
	Connections []scanner.Connection `json:"connections,omitempty"`
	ProcessTree []ProcessTreeEntry   `json:"process_tree,omitempty"`
	Env         []string             `json:"env,omitempty"`
	CmdLine     string               `json:"cmdline"`
	Docker      string               `json:"docker,omitempty"`
	Entry       scanner.PortEntry    `json:"entry"`
	RSS         int64                `json:"rss_bytes"`
	FDCount     int                  `json:"fd_count"`
}

// ProcessTreeEntry represents one level in the process parent chain.
type ProcessTreeEntry struct {
	Name string `json:"name"`
	PID  int    `json:"pid"`
}

// BuildPortDetail gathers extended information about a port entry.
func BuildPortDetail(entry *scanner.PortEntry) PortDetail {
	detail := PortDetail{
		Entry:  *entry,
		Docker: entry.Docker,
	}

	if entry.PID > 0 {
		detail.CmdLine = scanner.ReadCmdLine(entry.PID)
		detail.ProcessTree = buildProcessTree(entry.PID)
		detail.Env = scanner.ReadMaskedEnv(entry.PID)
		detail.FDCount = scanner.ReadFDCount(entry.PID)
		detail.RSS = scanner.ReadRSS(entry.PID)
		detail.Connections = scanner.ReadConnections(entry.PID)
	}

	return detail
}

func buildProcessTree(pid int) []ProcessTreeEntry {
	var tree []ProcessTreeEntry
	visited := make(map[int]struct{})

	current := pid
	for current > 0 {
		if _, ok := visited[current]; ok {
			break
		}
		visited[current] = struct{}{}

		name, ppid := scanner.ReadProcessParent(current)
		tree = append(tree, ProcessTreeEntry{PID: current, Name: name})
		current = ppid
	}

	return tree
}

// RenderPortDetail writes a styled detail view to w.
func RenderPortDetail(w io.Writer, d *PortDetail) {
	e := &d.Entry
	sep := separatorStyle.Render(strings.Repeat("─", 48))

	// Process section.
	fmt.Fprintln(w, sectionStyle.Render(fmt.Sprintf("Port %d", e.Port)))
	fmt.Fprintln(w, sep)
	field(w, "Protocol", e.Proto)
	field(w, "PID", fmt.Sprintf("%d", e.PID))
	field(w, "Process", e.DisplayName())
	field(w, "Command", d.CmdLine)
	field(w, "User", e.User)
	field(w, "Local Addr", fmtAddr(e.LocalAddr, e.Port))
	field(w, "State", e.State)
	field(w, "Uptime", e.UptimeString())

	if d.RSS > 0 {
		field(w, "Memory (RSS)", formatBytes(d.RSS))
	}
	if d.FDCount >= 0 {
		field(w, "Open FDs", fmt.Sprintf("%d", d.FDCount))
	}

	// Docker section.
	if d.Docker != "" {
		fmt.Fprintln(w)
		fmt.Fprintln(w, dockerLabelStyle.Render("Docker"))
		fmt.Fprintln(w, sep)
		field(w, "Container", d.Docker)
	}

	// Network connections.
	if len(d.Connections) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, sectionStyle.Render("Network Connections"))
		fmt.Fprintln(w, sep)
		for _, c := range d.Connections {
			fmt.Fprintf(w, "  %s:%d → %s:%d\n",
				c.LocalAddr, c.LocalPort, c.RemoteAddr, c.RemotePort)
		}
	}

	// Process tree.
	if len(d.ProcessTree) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, sectionStyle.Render("Process Tree"))
		fmt.Fprintln(w, sep)
		for i, p := range d.ProcessTree {
			indent := strings.Repeat("  ", i)
			fmt.Fprintf(w, "  %s%s (PID %d)\n", indent, p.Name, p.PID)
		}
	}

	// Environment.
	if len(d.Env) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, sectionStyle.Render("Environment (sensitive values masked)"))
		fmt.Fprintln(w, sep)
		for _, line := range d.Env {
			fmt.Fprintf(w, "  %s\n", line)
		}
	}
}

func field(w io.Writer, label, value string) {
	if value == "" {
		value = "-"
	}
	fmt.Fprintf(w, "  %s%s\n", labelStyle.Render(label), valueStyle.Render(value))
}

func fmtAddr(addr string, port uint16) string {
	if addr == "" {
		return fmt.Sprintf("*:%d", port)
	}
	return fmt.Sprintf("%s:%d", addr, port)
}

func formatBytes(b int64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case b >= gb:
		return fmt.Sprintf("%.1f GB", float64(b)/float64(gb))
	case b >= mb:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(mb))
	case b >= kb:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(kb))
	default:
		return fmt.Sprintf("%d B", b)
	}
}
