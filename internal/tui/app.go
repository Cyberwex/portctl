package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Cyberwex/portctl/internal/docker"
	"github.com/Cyberwex/portctl/internal/killer"
	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Config holds TUI configuration.
type Config struct {
	DockerClient docker.Client
	Interval     time.Duration
}

// Model is the top-level bubbletea model for the TUI dashboard.
type Model struct {
	lastRefresh time.Time
	scanner     scanner.PortScanner
	err         error
	killer      *killer.DefaultKiller
	config      Config
	detail      DetailModel
	statusMsg   string
	keys        KeyMap
	entries     []scanner.PortEntry
	filter      FilterModel
	filtered    []scanner.PortEntry
	sortCol     SortColumn
	cursor      int
	width       int
	height      int
	showHelp    bool
	confirmKill bool
	grouped     bool
}

// NewModel creates a new TUI model.
func NewModel(s scanner.PortScanner, k *killer.DefaultKiller, cfg Config) Model {
	if cfg.Interval == 0 {
		cfg.Interval = time.Second
	}
	return Model{
		config:  cfg,
		scanner: s,
		killer:  k,
		keys:    DefaultKeyMap(),
		sortCol: SortPort,
	}
}

// Messages.
type (
	scanResultMsg struct {
		err     error
		entries []scanner.PortEntry
	}
	tickMsg        struct{}
	clearStatusMsg struct{}
)

func doScan(s scanner.PortScanner, dc docker.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		entries, err := s.ScanListeningPorts(ctx)
		if err != nil {
			return scanResultMsg{err: err}
		}

		if dc != nil {
			enriched, enrichErr := docker.EnrichEntries(ctx, dc, entries)
			if enrichErr == nil {
				entries = enriched
			}
		}

		return scanResultMsg{entries: entries}
	}
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(_ time.Time) tea.Msg {
		return tickMsg{}
	})
}

func clearStatusCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(_ time.Time) tea.Msg {
		return clearStatusMsg{}
	})
}

// Init starts the first scan and the tick timer.
//
//nolint:gocritic // hugeParam: bubbletea requires value receiver for tea.Model interface
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		doScan(m.scanner, m.config.DockerClient),
		tickCmd(m.config.Interval),
	)
}

// Update handles all messages.
//
//nolint:gocritic // hugeParam: bubbletea requires value receiver for tea.Model interface
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case scanResultMsg:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.entries = msg.entries
			m.err = nil
		}
		m.lastRefresh = time.Now()
		m.applyFilterAndSort()
		return m, nil

	case tickMsg:
		return m, tea.Batch(
			doScan(m.scanner, m.config.DockerClient),
			tickCmd(m.config.Interval),
		)

	case clearStatusMsg:
		m.statusMsg = ""
		return m, nil
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Confirm kill mode — only y/n.
	if m.confirmKill {
		return m.handleConfirmKey(msg)
	}

	// Filter input mode.
	if m.filter.Active {
		return m.handleFilterKey(msg)
	}

	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, m.keys.Help):
		m.showHelp = !m.showHelp
		return m, nil

	case key.Matches(msg, m.keys.Escape):
		if m.showHelp {
			m.showHelp = false
		} else if m.detail.Visible {
			m.detail.Visible = false
		}
		return m, nil

	case key.Matches(msg, m.keys.Up):
		if m.cursor > 0 {
			m.cursor--
		}
		m.updateDetail()
		return m, nil

	case key.Matches(msg, m.keys.Down):
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
		}
		m.updateDetail()
		return m, nil

	case key.Matches(msg, m.keys.Filter):
		m.filter.Active = true
		m.filter.Input = ""
		return m, nil

	case key.Matches(msg, m.keys.Enter):
		if len(m.filtered) > 0 && m.cursor < len(m.filtered) {
			m.detail.Entry = &m.filtered[m.cursor]
			m.detail.Visible = true
		}
		return m, nil

	case key.Matches(msg, m.keys.Kill):
		if len(m.filtered) > 0 && m.cursor < len(m.filtered) {
			entry := &m.filtered[m.cursor]
			if entry.PID <= 0 {
				m.statusMsg = "Cannot kill system process"
				return m, clearStatusCmd()
			}
			m.confirmKill = true
		}
		return m, nil

	case key.Matches(msg, m.keys.Group):
		m.grouped = !m.grouped
		m.cursor = 0
		if m.grouped {
			m.statusMsg = "Grouped by process"
		} else {
			m.statusMsg = "Ungrouped"
		}
		return m, clearStatusCmd()

	case key.Matches(msg, m.keys.Sort):
		m.sortCol = NextSortColumn(m.sortCol)
		m.applyFilterAndSort()
		m.statusMsg = fmt.Sprintf("Sort: %s", m.sortCol)
		return m, clearStatusCmd()

	case key.Matches(msg, m.keys.Refresh):
		m.statusMsg = "Refreshing..."
		return m, tea.Batch(
			doScan(m.scanner, m.config.DockerClient),
			clearStatusCmd(),
		)
	}

	return m, nil
}

func (m *Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Yes):
		m.confirmKill = false
		if m.cursor < len(m.filtered) {
			entry := &m.filtered[m.cursor]
			err := m.killer.KillByPID(entry.PID, false)
			if err != nil {
				m.statusMsg = fmt.Sprintf("Kill failed: %v", err)
			} else {
				m.statusMsg = fmt.Sprintf("Killed PID %d (%s)", entry.PID, entry.DisplayName())
			}
			return m, tea.Batch(
				doScan(m.scanner, m.config.DockerClient),
				clearStatusCmd(),
			)
		}
		return m, nil

	default:
		m.confirmKill = false
		m.statusMsg = "Kill canceled"
		return m, clearStatusCmd()
	}
}

func (m *Model) handleFilterKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Escape):
		m.filter.Active = false
		m.filter.Input = ""
		m.applyFilterAndSort()
		return m, nil
	case msg.Type == tea.KeyBackspace:
		if m.filter.Input != "" {
			m.filter.Input = m.filter.Input[:len(m.filter.Input)-1]
		}
		m.cursor = 0
		m.applyFilterAndSort()
		return m, nil
	case msg.Type == tea.KeyEnter:
		m.filter.Active = false
		return m, nil
	case msg.Type == tea.KeyRunes:
		m.filter.Input += string(msg.Runes)
		m.cursor = 0
		m.applyFilterAndSort()
		return m, nil
	}
	return m, nil
}

func (m *Model) applyFilterAndSort() {
	m.filtered = m.filter.Apply(m.entries)
	SortEntries(m.filtered, m.sortCol)
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
	m.updateDetail()
}

func (m *Model) updateDetail() {
	if m.detail.Visible && m.cursor < len(m.filtered) {
		m.detail.Entry = &m.filtered[m.cursor]
	}
}

// View renders the entire TUI.
//
//nolint:gocritic // hugeParam: bubbletea requires value receiver for tea.Model interface
func (m Model) View() string {
	if m.width < minWidth || m.height < minHeight {
		return tooSmallStyle.
			Width(m.width).
			Height(m.height).
			Render(fmt.Sprintf("Terminal too small (%dx%d)\nMinimum: %dx%d", m.width, m.height, minWidth, minHeight))
	}

	if m.showHelp {
		return m.viewHelp()
	}

	var sections []string

	// Header.
	sections = append(sections, m.viewHeader())

	// Filter bar (if active).
	if filterView := m.filter.View(len(m.entries), len(m.filtered)); filterView != "" {
		sections = append(sections, filterView)
	}

	// Confirm kill bar.
	if m.confirmKill && m.cursor < len(m.filtered) {
		entry := &m.filtered[m.cursor]
		sections = append(sections, confirmStyle.Render(
			fmt.Sprintf(" Kill PID %d (%s) on port %d? [y/n] ", entry.PID, entry.DisplayName(), entry.Port)))
	}

	// Main content: table (+ optional detail panel).
	headerLines := len(sections) + 1 // +1 for status bar
	tableHeight := m.height - headerLines - 1
	if tableHeight < 1 {
		tableHeight = 1
	}

	tableView := m.viewTable(tableHeight)
	if m.detail.Visible {
		detailView := m.detail.View(tableHeight)
		tableWidth := m.width - 44
		if tableWidth < 30 {
			tableWidth = 30
		}
		tableView = lipgloss.NewStyle().Width(tableWidth).Height(tableHeight).Render(tableView)
		mainContent := lipgloss.JoinHorizontal(lipgloss.Top, tableView, detailView)
		sections = append(sections, mainContent)
	} else {
		sections = append(sections, tableView)
	}

	// Status bar.
	sections = append(sections, m.viewStatusBar())

	return strings.Join(sections, "\n")
}

func (m *Model) viewHeader() string {
	title := headerStyle.Render(" portctl watch ")
	hint := headerHintStyle.Render(" ? help  q quit ")
	gap := m.width - lipgloss.Width(title) - lipgloss.Width(hint)
	if gap < 0 {
		gap = 0
	}
	padding := lipgloss.NewStyle().
		Background(colorAccent).
		Render(strings.Repeat(" ", gap))
	return title + padding + hint
}

func (m *Model) viewTable(height int) string {
	rows := make([]string, 0, height+2)

	if !m.grouped {
		rows = append(rows, RenderTableHeader(m.width))
	}

	if m.err != nil {
		rows = append(rows, errorMsgStyle.Render(fmt.Sprintf("  %v", m.err)))
		return strings.Join(rows, "\n")
	}

	if len(m.filtered) == 0 {
		rows = append(rows, emptyStateStyle.Width(m.width).Render(
			"\n  No listening ports found.\n  Waiting for next scan..."))
		return strings.Join(rows, "\n")
	}

	if m.grouped {
		return m.viewGroupedTable(rows, height)
	}

	visibleRows := height - 1
	if visibleRows < 1 {
		visibleRows = 1
	}

	scrollOffset := 0
	if m.cursor >= visibleRows {
		scrollOffset = m.cursor - visibleRows + 1
	}

	end := scrollOffset + visibleRows
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	for i := scrollOffset; i < end; i++ {
		rows = append(rows, RenderTableRow(&m.filtered[i], m.width, i == m.cursor))
	}

	return strings.Join(rows, "\n")
}

func (m *Model) viewGroupedTable(rows []string, height int) string {
	groups := GroupByProcess(m.filtered)
	visibleRows := height
	if visibleRows < 1 {
		visibleRows = 1
	}

	line := 0
	scrollOffset := 0
	if m.cursor >= visibleRows {
		scrollOffset = m.cursor - visibleRows + 1
	}

	for _, g := range groups {
		if line >= scrollOffset+visibleRows {
			break
		}
		if line >= scrollOffset {
			summary := RenderGroupHeader(g, m.width, line == m.cursor)
			rows = append(rows, summary)
		}
		line++
	}

	return strings.Join(rows, "\n")
}

func (m *Model) viewStatusBar() string {
	var parts []string

	// Process count.
	countStr := statusCountStyle.Render(fmt.Sprintf("%d ports", len(m.filtered)))
	parts = append(parts, countStr)

	// Filter indicator.
	if m.filter.Input != "" {
		parts = append(parts, statusFilterStyle.Render(fmt.Sprintf("filter: %q", m.filter.Input)))
	}

	// Sort indicator.
	parts = append(parts, statusDescStyle.Render(fmt.Sprintf("sort: %s", m.sortCol)))

	// Last refresh.
	if !m.lastRefresh.IsZero() {
		ago := time.Since(m.lastRefresh).Round(time.Second)
		parts = append(parts, statusDescStyle.Render(fmt.Sprintf("updated %s ago", ago)))
	}

	// Status message.
	if m.statusMsg != "" {
		parts = append(parts, statusFilterStyle.Render(m.statusMsg))
	}

	// Keybinding hints.
	hints := statusDescStyle.Render("/ filter  K kill  s sort  g group  ? help")

	left := strings.Join(parts, "  ")
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(hints)
	if gap < 1 {
		gap = 1
	}

	return statusBarStyle.Width(m.width).Render(left + strings.Repeat(" ", gap) + hints)
}

func (m *Model) viewHelp() string {
	entries := HelpEntries()

	// Build aligned key-description rows.
	helpRows := make([]string, len(entries))
	for i, e := range entries {
		helpRows[i] = helpKeyStyle.Render(e.Key) + helpDescriptionStyle.Render(e.Desc)
	}
	body := strings.Join(helpRows, "\n")

	// Measure body width for centering title and footer.
	bodyWidth := lipgloss.Width(helpRows[0])

	title := lipgloss.NewStyle().
		Width(bodyWidth).
		Align(lipgloss.Center).
		Render(helpTitleStyle.Render("Keyboard Shortcuts"))

	footer := lipgloss.NewStyle().
		Width(bodyWidth).
		Align(lipgloss.Center).
		Render(statusDescStyle.Render("Press ? or esc to close"))

	content := title + "\n\n" + body + "\n\n" + footer

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		helpOverlayStyle.Render(content))
}
