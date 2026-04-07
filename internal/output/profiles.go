package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/charmbracelet/lipgloss"
)

var (
	profileHeader = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#7C3AED", Dark: "#A78BFA"})
	profileDim    = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#9CA3AF", Dark: "#6B7280"})
)

type category struct {
	name    string
	entries []scanner.PortEntry
}

// RenderProfile groups ports by detected category and prints a dev-stack summary.
func RenderProfile(w io.Writer, entries []scanner.PortEntry) {
	groups := categorize(entries)

	// Stack detection header.
	detected := detectStack(entries)
	if detected != "" {
		fmt.Fprintf(w, "Detected: %s\n\n", detected)
	}

	for _, g := range groups {
		if len(g.entries) == 0 {
			continue
		}
		fmt.Fprintln(w, profileHeader.Render(g.name))
		fmt.Fprintln(w, profileDim.Render(strings.Repeat("─", 50)))
		for i := range g.entries {
			e := &g.entries[i]
			docker := ""
			if e.Docker != "" {
				docker = fmt.Sprintf(" [%s]", e.Docker)
			}
			fmt.Fprintf(w, "  %-7d %-15s %s%s\n", e.Port, e.DisplayName(), e.LocalAddr, docker)
		}
		fmt.Fprintln(w)
	}
}

func categorize(entries []scanner.PortEntry) []category {
	cats := []category{
		{name: "Dev Servers"},
		{name: "Databases"},
		{name: "Caches"},
		{name: "Docker"},
		{name: "System"},
		{name: "IDE / Editors"},
		{name: "Other"},
	}

	for i := range entries {
		idx := classifyEntry(&entries[i])
		cats[idx].entries = append(cats[idx].entries, entries[i])
	}

	return cats
}

func classifyEntry(e *scanner.PortEntry) int {
	name := strings.ToLower(e.DisplayName())
	port := e.Port

	// Docker containers get their own section.
	if e.Docker != "" {
		return 3
	}

	// Databases.
	switch {
	case strings.Contains(name, "postgres"), port == 5432:
		return 1
	case strings.Contains(name, "mysql"), strings.Contains(name, "mysqld"), port == 3306:
		return 1
	case strings.Contains(name, "mongo"), port == 27017:
		return 1
	}

	// Caches.
	switch {
	case strings.Contains(name, "redis"), port == 6379:
		return 2
	case strings.Contains(name, "memcached"), port == 11211:
		return 2
	}

	// Dev servers — common frameworks/ports.
	switch {
	case strings.Contains(name, "node"), strings.Contains(name, "deno"), strings.Contains(name, "bun"):
		return 0
	case strings.Contains(name, "python"), strings.Contains(name, "uvicorn"), strings.Contains(name, "gunicorn"):
		return 0
	case strings.Contains(name, "java"), strings.Contains(name, "spring"):
		return 0
	case strings.Contains(name, "ruby"), strings.Contains(name, "puma"), strings.Contains(name, "rails"):
		return 0
	case strings.Contains(name, "nginx"), strings.Contains(name, "caddy"), strings.Contains(name, "traefik"):
		return 0
	case port == 3000, port == 3001, port == 4200, port == 5173, port == 5174,
		port == 8000, port == 8080, port == 8443, port == 9000:
		return 0
	}

	// IDE / Editors — VS Code remote server, Cursor, etc.
	if strings.HasPrefix(name, "code-") || strings.Contains(name, "vscode") ||
		strings.Contains(name, "cursor") {
		return 5
	}

	// System.
	if e.PID == 0 || port < 1024 {
		return 4
	}

	return 6
}

// detectStack summarizes the tech stack based on port entries.
func detectStack(entries []scanner.PortEntry) string {
	var parts []string
	seen := make(map[string]bool)

	for i := range entries {
		name := strings.ToLower(entries[i].DisplayName())
		port := entries[i].Port

		var label string
		switch {
		case (strings.Contains(name, "node") || strings.Contains(name, "deno")) && !seen["js"]:
			label = guessJSFramework(port)
			seen["js"] = true
		case strings.Contains(name, "python") && !seen["py"]:
			label = "Python"
			seen["py"] = true
		case strings.Contains(name, "java") && !seen["java"]:
			label = "Java"
			if port == 8080 {
				label = "Spring Boot"
			}
			seen["java"] = true
		case (strings.Contains(name, "postgres") || port == 5432) && !seen["pg"]:
			label = "PostgreSQL"
			seen["pg"] = true
		case (strings.Contains(name, "redis") || port == 6379) && !seen["redis"]:
			label = "Redis"
			seen["redis"] = true
		case (strings.Contains(name, "mysql") || port == 3306) && !seen["mysql"]:
			label = "MySQL"
			seen["mysql"] = true
		case (strings.Contains(name, "mongo") || port == 27017) && !seen["mongo"]:
			label = "MongoDB"
			seen["mongo"] = true
		case strings.Contains(name, "nginx") && !seen["nginx"]:
			label = "nginx"
			seen["nginx"] = true
		}
		if label != "" {
			parts = append(parts, label)
		}
	}

	return strings.Join(parts, ", ")
}

// guessJSFramework tries to identify which JS framework is running on a port.
func guessJSFramework(port uint16) string {
	switch port {
	case 5173, 5174:
		return "Vite"
	case 3000:
		return "Next.js/React"
	case 4200:
		return "Angular"
	case 8080:
		return "Vue CLI"
	case 3001:
		return "Node.js"
	default:
		return "Node.js"
	}
}
