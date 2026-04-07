package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/charmbracelet/lipgloss"
)

var hintStyle = lipgloss.NewStyle().
	Foreground(lipgloss.AdaptiveColor{Light: "#9CA3AF", Dark: "#6B7280"}).
	Italic(true)

// PrintSuggestions analyzes scan results and prints helpful hints.
// Only prints when there's something worth saying.
func PrintSuggestions(w io.Writer, entries []scanner.PortEntry) {
	hints := gatherHints(entries)
	if len(hints) == 0 {
		return
	}

	fmt.Fprintln(w)
	for _, h := range hints {
		fmt.Fprintln(w, hintStyle.Render("  "+h))
	}
}

func gatherHints(entries []scanner.PortEntry) []string {
	var hints []string

	// Count by process name.
	processCounts := make(map[string]int)
	for i := range entries {
		name := strings.ToLower(entries[i].DisplayName())
		if name != "" && name != "[system]" {
			processCounts[name]++
		}
	}

	// Stale dev servers: 5+ of the same process.
	for name, count := range processCounts {
		if count >= 5 {
			hints = append(hints, fmt.Sprintf(
				"You have %d %s processes — stale dev servers? Try: portctl kill --name %s",
				count, name, name))
		}
	}

	// Framework hints for well-known dev ports.
	for i := range entries {
		e := &entries[i]
		if e.PID == 0 || e.Docker != "" {
			continue
		}
		label := identifyFramework(e)
		if label != "" {
			hints = append(hints, fmt.Sprintf(
				"Port %d looks like %s (%s)", e.Port, label, e.DisplayName()))
		}
	}

	return hints
}

func identifyFramework(e *scanner.PortEntry) string {
	name := strings.ToLower(e.DisplayName())
	isNode := strings.Contains(name, "node")

	switch {
	case isNode && e.Port == 5173:
		return "a Vite dev server"
	case isNode && e.Port == 5174:
		return "a Vite HMR server"
	case isNode && e.Port == 3000:
		return "Next.js or Create React App"
	case isNode && e.Port == 4200:
		return "Angular CLI"
	case isNode && e.Port == 8080:
		return "Vue CLI or webpack-dev-server"
	case strings.Contains(name, "java") && e.Port == 8080:
		return "Spring Boot"
	case strings.Contains(name, "python") && e.Port == 8000:
		return "Django or FastAPI"
	case strings.Contains(name, "ruby") && e.Port == 3000:
		return "Rails"
	}
	return ""
}
