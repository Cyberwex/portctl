package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/Cyberwex/portctl/internal/docker"
	"github.com/Cyberwex/portctl/internal/output"
	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info <port>",
	Short: "Everything about a specific port",
	Long: `Deep-dive into a single port: who's listening, the full command line,
process tree, memory usage, open file descriptors, network connections,
and environment variables (secrets are masked).`,
	Example: `  portctl info 3000
  portctl info 5432 --json`,
	Args: cobra.ExactArgs(1),
	RunE: runInfo,
}

func init() {
	rootCmd.AddCommand(infoCmd)
}

func runInfo(_ *cobra.Command, args []string) error {
	portNum, err := strconv.ParseUint(args[0], 10, 16)
	if err != nil {
		return fmt.Errorf("%q isn't a valid port number", args[0])
	}
	port := uint16(portNum)

	ctx := context.Background()
	s := scanner.NewPortScanner()

	entries, err := s.ScanListeningPorts(ctx)
	if err != nil {
		return fmt.Errorf("can't read ports — try running with sudo for the full picture")
	}

	if dc, err := docker.NewClient(); err == nil {
		if enriched, err := docker.EnrichEntries(ctx, dc, entries); err == nil {
			entries = enriched
		}
	}

	var target *scanner.PortEntry
	for i := range entries {
		if entries[i].Port == port {
			target = &entries[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("nothing listening on port %d", port)
	}

	detail := output.BuildPortDetail(target)

	if jsonOutput {
		enc, _ := json.MarshalIndent(detail, "", "  ")
		fmt.Fprintln(os.Stdout, string(enc))
		return nil
	}

	output.RenderPortDetail(os.Stdout, &detail)
	return nil
}
