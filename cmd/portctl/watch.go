package main

import (
	"fmt"
	"time"

	"github.com/Cyberwex/portctl/internal/docker"
	"github.com/Cyberwex/portctl/internal/killer"
	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/Cyberwex/portctl/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Live dashboard — like htop for ports",
	Long: `Launch an interactive terminal UI that shows all listening ports,
refreshes automatically, and lets you filter, sort, and kill processes
without leaving the dashboard.

Press ? inside the TUI for keyboard shortcuts.`,
	Example: `  portctl watch
  portctl watch --interval 2s`,
	RunE: runWatch,
}

var watchInterval time.Duration

func init() {
	watchCmd.Flags().DurationVarP(&watchInterval, "interval", "i", time.Second, "Refresh interval")
	rootCmd.AddCommand(watchCmd)
}

func runWatch(_ *cobra.Command, _ []string) error {
	s := scanner.NewPortScanner()
	k := killer.NewProcessKiller(s)

	cfg := tui.Config{Interval: watchInterval}

	// Docker socket might not exist, might be permission-denied, might be
	// a potato. All fine — we just won't show container info.
	if dc, err := docker.NewClient(); err == nil {
		cfg.DockerClient = dc
	}

	model := tui.NewModel(s, k, cfg)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("TUI crashed: %w", err)
	}
	return nil
}
