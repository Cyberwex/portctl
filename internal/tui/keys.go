package tui

import "github.com/charmbracelet/bubbles/key"

// KeyMap holds all keybindings for the TUI.
type KeyMap struct {
	Up      key.Binding
	Down    key.Binding
	Filter  key.Binding
	Escape  key.Binding
	Enter   key.Binding
	Kill    key.Binding
	Sort    key.Binding
	Group   key.Binding
	Refresh key.Binding
	Help    key.Binding
	Quit    key.Binding
	Yes     key.Binding
	No      key.Binding
}

// DefaultKeyMap returns the standard keybindings.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("up/k", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("down/j", "down"),
		),
		Filter: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "filter"),
		),
		Escape: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back/clear"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "details"),
		),
		Kill: key.NewBinding(
			key.WithKeys("K"),
			key.WithHelp("K", "kill process"),
		),
		Sort: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "cycle sort"),
		),
		Group: key.NewBinding(
			key.WithKeys("g"),
			key.WithHelp("g", "group by process"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "refresh"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		Yes: key.NewBinding(key.WithKeys("y")),
		No:  key.NewBinding(key.WithKeys("n")),
	}
}

// HelpEntries returns ordered help text for the help overlay.
func HelpEntries() []struct{ Key, Desc string } {
	return []struct{ Key, Desc string }{
		{"up/k", "Move up"},
		{"down/j", "Move down"},
		{"/", "Filter by port or process"},
		{"esc", "Clear filter / close panel"},
		{"enter", "Show process details"},
		{"K", "Kill selected process"},
		{"s", "Cycle sort column"},
		{"g", "Group by process name"},
		{"r", "Force refresh"},
		{"?", "Toggle this help"},
		{"q", "Quit"},
	}
}
