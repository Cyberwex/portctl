package main

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	jsonOutput  bool
	plainOutput bool
	noColor     bool
	quiet       bool
	verbose     bool
)

var rootCmd = &cobra.Command{
	Use:   "portctl",
	Short: "See what's running on your ports",
	Long: `portctl — never google "kill process on port" again.

Scan, kill, and monitor processes that are using your ports.
Think of it as lsof meets htop meets docker ps.`,
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	rootCmd.PersistentFlags().BoolVar(&plainOutput, "plain", false, "Tab-separated output, no headers (for piping)")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable colors")
	rootCmd.PersistentFlags().BoolVar(&quiet, "quiet", false, "Minimal output")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "Debug logging")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
