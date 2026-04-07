package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/charmbracelet/lipgloss"
)

// SortColumn identifies which column the table is sorted by.
type SortColumn int

// Sort column constants.
const (
	SortPort SortColumn = iota
	SortPID
	SortProcess
	SortUser
	SortUptime
	sortColumnCount
)

// String returns the display label for a sort column.
func (s SortColumn) String() string {
	switch s {
	case SortPort:
		return "PORT"
	case SortPID:
		return "PID"
	case SortProcess:
		return "PROCESS"
	case SortUser:
		return "USER"
	case SortUptime:
		return "UPTIME"
	default:
		return "PORT"
	}
}

// NextSortColumn cycles to the next sort column.
func NextSortColumn(c SortColumn) SortColumn {
	return (c + 1) % sortColumnCount
}

// SortEntries sorts entries by the given column.
func SortEntries(entries []scanner.PortEntry, col SortColumn) {
	sort.SliceStable(entries, func(i, j int) bool {
		switch col {
		case SortPID:
			return entries[i].PID < entries[j].PID
		case SortProcess:
			return entries[i].DisplayName() < entries[j].DisplayName()
		case SortUser:
			return entries[i].User < entries[j].User
		case SortUptime:
			return entries[i].Uptime() > entries[j].Uptime() // Longest first.
		default:
			return entries[i].Port < entries[j].Port
		}
	})
}

// Column widths.
var columns = []struct {
	header string
	width  int
	right  bool
}{
	{"PORT", 7, true},
	{"PROTO", 6, false},
	{"PID", 8, true},
	{"PROCESS", 16, false},
	{"USER", 10, false},
	{"LOCAL_ADDR", 16, false},
	{"STATE", 7, false},
	{"UPTIME", 8, false},
	{"DOCKER", 14, false},
}

// RenderTableHeader returns the styled header row.
func RenderTableHeader(width int) string {
	cells := make([]string, len(columns))
	for i, c := range columns {
		cells[i] = padCell(c.header, c.width, c.right)
	}
	row := strings.Join(cells, " ")
	if len(row) > width {
		row = row[:width]
	}
	return tableHeaderStyle.Width(width).Render(row)
}

// RenderTableRow returns a styled row for a single entry.
func RenderTableRow(e *scanner.PortEntry, width int, selected bool) string {
	docker := e.Docker
	if docker == "" {
		docker = "\u2014"
	}

	localAddr := e.LocalAddr
	if localAddr == "" {
		localAddr = "*"
	}

	cells := []string{
		padCell(fmt.Sprintf("%d", e.Port), columns[0].width, columns[0].right),
		padCell(e.Proto, columns[1].width, columns[1].right),
		padCell(fmt.Sprintf("%d", e.PID), columns[2].width, columns[2].right),
		padCell(e.DisplayName(), columns[3].width, columns[3].right),
		padCell(e.User, columns[4].width, columns[4].right),
		padCell(localAddr, columns[5].width, columns[5].right),
		padCell(e.State, columns[6].width, columns[6].right),
		padCell(e.UptimeString(), columns[7].width, columns[7].right),
		padCell(docker, columns[8].width, columns[8].right),
	}

	row := strings.Join(cells, " ")
	if len(row) > width {
		row = row[:width]
	}

	style := normalRowStyle
	switch {
	case selected:
		style = selectedRowStyle
	case e.PID == 0:
		style = dimRowStyle
	case e.Docker != "":
		style = lipgloss.NewStyle().Foreground(colorDocker)
	}

	return style.Width(width).Render(row)
}

func padCell(s string, width int, rightAlign bool) string {
	if len(s) >= width {
		return s[:width]
	}
	pad := width - len(s)
	if rightAlign {
		return strings.Repeat(" ", pad) + s
	}
	return s + strings.Repeat(" ", pad)
}

// ProcessGroup is a set of entries collapsed under one process name.
type ProcessGroup struct {
	Name    string
	Entries []scanner.PortEntry
}

// GroupByProcess collapses entries by process name, preserving order of first appearance.
func GroupByProcess(entries []scanner.PortEntry) []ProcessGroup {
	order := make([]string, 0)
	byName := make(map[string]*ProcessGroup)

	for i := range entries {
		name := entries[i].DisplayName()
		if name == "" {
			name = "[unknown]"
		}
		g, exists := byName[name]
		if !exists {
			g = &ProcessGroup{Name: name}
			byName[name] = g
			order = append(order, name)
		}
		g.Entries = append(g.Entries, entries[i])
	}

	groups := make([]ProcessGroup, len(order))
	for i, name := range order {
		groups[i] = *byName[name]
	}
	return groups
}

// RenderGroupHeader renders one collapsed group row: "node (5 ports: 3000, 3001, 5173, 5174, 8080)"
func RenderGroupHeader(g ProcessGroup, width int, selected bool) string {
	ports := make([]string, 0, len(g.Entries))
	for i := range g.Entries {
		ports = append(ports, fmt.Sprintf("%d", g.Entries[i].Port))
	}

	portList := strings.Join(ports, ", ")
	label := "port"
	if len(g.Entries) > 1 {
		label = "ports"
	}

	row := fmt.Sprintf("  %-16s  %d %s: %s", g.Name, len(g.Entries), label, portList)
	if len(row) > width {
		row = row[:width-1] + "…"
	}

	style := normalRowStyle
	switch {
	case selected:
		style = selectedRowStyle
	case g.Entries[0].PID == 0:
		style = dimRowStyle
	}

	return style.Width(width).Render(row)
}
