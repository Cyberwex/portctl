package tui

import (
	"fmt"
	"strings"

	"github.com/Cyberwex/portctl/internal/scanner"
)

// DetailModel holds the detail panel state.
type DetailModel struct {
	Entry   *scanner.PortEntry
	Visible bool
}

// View renders the detail panel for the selected entry.
func (d *DetailModel) View(height int) string {
	if !d.Visible || d.Entry == nil {
		return ""
	}

	e := d.Entry
	title := detailTitleStyle.Render(fmt.Sprintf("Process Details — Port %d", e.Port))

	rows := []string{
		title,
		"",
		detailRow("PID", fmt.Sprintf("%d", e.PID)),
		detailRow("Process", e.DisplayName()),
		detailRow("Protocol", e.Proto),
		detailRow("Local Addr", displayAddr(e.LocalAddr, e.Port)),
		detailRow("State", e.State),
		detailRow("User", e.User),
		detailRow("Uptime", e.UptimeString()),
	}

	if e.Docker != "" {
		rows = append(rows,
			"",
			detailDockerStyle.Render("Docker Container"),
			detailRow("Container", e.Docker),
		)
	}

	rows = append(rows,
		"",
		detailLabelStyle.Render("Press esc to close"),
	)

	content := strings.Join(rows, "\n")

	panelHeight := height - 4
	if panelHeight < 5 {
		panelHeight = 5
	}

	return detailBorderStyle.
		Width(40).
		Height(panelHeight).
		Render(content)
}

func detailRow(label, value string) string {
	if value == "" {
		value = "-"
	}
	return detailLabelStyle.Render(label) + detailValueStyle.Render(value)
}

func displayAddr(addr string, port uint16) string {
	if addr == "" {
		return fmt.Sprintf("*:%d", port)
	}
	return fmt.Sprintf("%s:%d", addr, port)
}
