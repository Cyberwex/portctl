package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Cyberwex/portctl/internal/output"
	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose common port problems",
	Long: `Scan your ports and flag anything suspicious: stale dev servers,
duplicate listeners, and processes you probably forgot about.

Like a code review, but for your ports.`,
	Example: `  portctl doctor`,
	RunE:    runDoctor,
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}

func runDoctor(_ *cobra.Command, _ []string) error {
	ctx := context.Background()
	s := scanner.NewPortScanner()

	entries, err := s.ScanListeningPorts(ctx)
	if err != nil {
		return fmt.Errorf("can't read ports — try running with sudo for the full picture")
	}

	scanner.SortByPort(entries)
	output.RenderDiagnosis(os.Stdout, entries)
	return nil
}
