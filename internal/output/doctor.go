package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/charmbracelet/lipgloss"
)

var (
	okStyle   = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#059669", Dark: "#34D399"})
	warnStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#D97706", Dark: "#FBBF24"})
	badStyle  = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#F87171"})
	dimStyle  = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#9CA3AF", Dark: "#6B7280"})
)

// RenderDiagnosis analyzes ports and prints a color-coded health check.
func RenderDiagnosis(w io.Writer, entries []scanner.PortEntry) {
	if len(entries) == 0 {
		fmt.Fprintln(w, okStyle.Render("No ports in use. Your machine is a clean slate."))
		return
	}

	fmt.Fprintf(w, "Checking %d listening ports...\n\n", len(entries))

	issues := 0

	byProcess := make(map[string][]scanner.PortEntry)
	for i := range entries {
		name := strings.ToLower(entries[i].DisplayName())
		byProcess[name] = append(byProcess[name], entries[i])
	}

	for name, group := range byProcess {
		if name == "[system]" || name == "" {
			continue
		}
		if len(group) >= 5 {
			issues++
			fmt.Fprintf(w, "%s  %d %s processes listening\n",
				badStyle.Render("!!"), len(group), name)
			fmt.Fprintf(w, "    Ports: %s\n", fmtPortList(group))
			fmt.Fprintf(w, "    %s\n\n",
				dimStyle.Render("Probably stale dev servers. Run: portctl kill --name "+name))
		} else if len(group) >= 3 {
			issues++
			fmt.Fprintf(w, "%s  %d %s processes — might be more than you need\n",
				warnStyle.Render("??"), len(group), name)
			fmt.Fprintf(w, "    Ports: %s\n\n", fmtPortList(group))
		}
	}

	devPorts := map[uint16]string{
		3000: "Next.js/React", 3001: "Node.js dev", 4200: "Angular",
		5173: "Vite", 5174: "Vite HMR", 8000: "Django/FastAPI",
		8080: "Spring/Vue/webpack",
	}
	for i := range entries {
		e := &entries[i]
		if e.PID == 0 {
			continue
		}
		framework, known := devPorts[e.Port]
		if !known {
			continue
		}
		if e.Uptime().Hours() > 24 {
			issues++
			fmt.Fprintf(w, "%s  Port %d (%s) has been running for %s — still need it?\n",
				warnStyle.Render("??"), e.Port, framework, e.UptimeString())
			fmt.Fprintf(w, "    %s (PID %d)\n", e.DisplayName(), e.PID)
			fmt.Fprintf(w, "    %s\n\n",
				dimStyle.Render(fmt.Sprintf("Kill it: portctl kill %d", e.Port)))
		}
	}

	var systemCount int
	for i := range entries {
		if entries[i].PID == 0 || entries[i].Port < 1024 {
			systemCount++
		}
	}
	if systemCount > 0 {
		fmt.Fprintf(w, "%s  %d system/privileged ports — these are fine\n\n",
			okStyle.Render("OK"), systemCount)
	}

	if issues == 0 {
		fmt.Fprintln(w, okStyle.Render("Everything looks clean. No issues found."))
	} else {
		noun := "things"
		if issues == 1 {
			noun = "thing"
		}
		fmt.Fprintf(w, "%s\n",
			dimStyle.Render(fmt.Sprintf("Found %d %s worth looking at.", issues, noun)))
	}
}

func fmtPortList(entries []scanner.PortEntry) string {
	ports := make([]string, len(entries))
	for i := range entries {
		ports[i] = fmt.Sprintf("%d", entries[i].Port)
	}
	return strings.Join(ports, ", ")
}
