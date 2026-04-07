// Package tui implements the interactive terminal dashboard for portctl.
package tui

import "github.com/charmbracelet/lipgloss"

// Color palette — uses AdaptiveColor so the TUI looks good in both
// light and dark terminals.
var (
	colorAccent  = lipgloss.AdaptiveColor{Light: "#7C3AED", Dark: "#A78BFA"} // Purple
	colorSubtle  = lipgloss.AdaptiveColor{Light: "#9CA3AF", Dark: "#6B7280"} // Gray
	colorSuccess = lipgloss.AdaptiveColor{Light: "#059669", Dark: "#34D399"} // Green
	colorDanger  = lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#F87171"} // Red
	colorDocker  = lipgloss.AdaptiveColor{Light: "#2563EB", Dark: "#60A5FA"} // Blue
	colorBg      = lipgloss.AdaptiveColor{Light: "#F3F4F6", Dark: "#1F2937"} // Bg
	colorFg      = lipgloss.AdaptiveColor{Light: "#111827", Dark: "#F9FAFB"} // Fg
)

// Header bar styles.
var (
	headerStyle = lipgloss.NewStyle().
			Background(colorAccent).
			Foreground(lipgloss.Color("#FFFFFF")).
			Bold(true).
			Padding(0, 1)

	headerHintStyle = lipgloss.NewStyle().
			Background(colorAccent).
			Foreground(lipgloss.Color("#E0D5FF")).
			Padding(0, 1)
)

// Table styles.
var (
	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorAccent).
				BorderBottom(true).
				BorderStyle(lipgloss.NormalBorder()).
				BorderForeground(colorSubtle)

	selectedRowStyle = lipgloss.NewStyle().
				Background(colorAccent).
				Foreground(lipgloss.Color("#FFFFFF")).
				Bold(true)

	normalRowStyle = lipgloss.NewStyle()

	dimRowStyle = lipgloss.NewStyle().
			Foreground(colorSubtle)
)

// Status bar at the bottom.
var (
	statusBarStyle = lipgloss.NewStyle().
			Background(colorBg).
			Foreground(colorFg).
			Padding(0, 1)

	statusDescStyle = lipgloss.NewStyle().
			Foreground(colorSubtle).
			MarginRight(2)

	statusCountStyle = lipgloss.NewStyle().
				Foreground(colorSuccess).
				Bold(true)

	statusFilterStyle = lipgloss.NewStyle().
				Foreground(colorDanger).
				Bold(true)
)

// Filter bar.
var (
	filterBarStyle = lipgloss.NewStyle().
			Background(colorBg).
			Foreground(colorFg).
			Padding(0, 1)

	filterPromptStyle = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true)

	filterCountStyle = lipgloss.NewStyle().
				Foreground(colorSubtle)
)

// Detail panel.
var (
	detailBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorAccent).
				Padding(1, 2)

	detailTitleStyle = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true).
				MarginBottom(1)

	detailLabelStyle = lipgloss.NewStyle().
				Foreground(colorSubtle).
				Width(14)

	detailValueStyle = lipgloss.NewStyle().
				Foreground(colorFg)

	detailDockerStyle = lipgloss.NewStyle().
				Foreground(colorDocker).
				Bold(true)
)

// Help overlay.
var (
	helpOverlayStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorAccent).
				Padding(1, 3)

	helpKeyStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			Width(8).
			Align(lipgloss.Right).
			MarginRight(3)

	helpDescriptionStyle = lipgloss.NewStyle().
				Foreground(colorFg)

	helpTitleStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			MarginBottom(1)
)

// Message styles.
var (
	errorMsgStyle = lipgloss.NewStyle().
			Foreground(colorDanger).
			Bold(true)

	emptyStateStyle = lipgloss.NewStyle().
			Foreground(colorSubtle).
			Align(lipgloss.Center)

	tooSmallStyle = lipgloss.NewStyle().
			Foreground(colorDanger).
			Align(lipgloss.Center).
			Bold(true)

	confirmStyle = lipgloss.NewStyle().
			Foreground(colorDanger).
			Bold(true)
)

const (
	minWidth  = 60
	minHeight = 10
)
