package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/Cyberwex/portctl/internal/docker"
	"github.com/Cyberwex/portctl/internal/output"
	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "See what's hogging your ports",
	Long: `Show every listening port on your machine and the process behind it.

You know that moment when port 3000 is "already in use" but you have
no idea what's using it? That's what scan is for.`,
	Example: `  portctl scan
  portctl scan --port 3000
  portctl scan --range 8000-9000
  portctl scan --docker
  portctl scan --filter node
  portctl scan --plain | awk '{print $1}'
  portctl scan --profile`,
	RunE: runScan,
}

var (
	scanPort    uint16
	scanRange   string
	scanFilter  string
	scanDocker  bool
	scanProfile bool
)

func init() {
	scanCmd.Flags().Uint16VarP(&scanPort, "port", "p", 0, "Show a specific port")
	scanCmd.Flags().StringVarP(&scanRange, "range", "r", "", "Port range (e.g. 8000-9000)")
	scanCmd.Flags().StringVarP(&scanFilter, "filter", "f", "", "Filter by process name")
	scanCmd.Flags().BoolVarP(&scanDocker, "docker", "d", false, "Include Docker containers")
	scanCmd.Flags().BoolVar(&scanProfile, "profile", false, "Auto-detect your dev stack and group by category")
	rootCmd.AddCommand(scanCmd)
}

func runScan(_ *cobra.Command, _ []string) error {
	ctx := context.Background()
	s := scanner.NewPortScanner()

	var (
		entries    []scanner.PortEntry
		scanErr    error
		dockerMaps map[uint16]docker.PortMapping
	)

	if scanDocker || scanProfile {
		// Port scan and Docker API call run in parallel.
		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()
			entries, scanErr = s.ScanListeningPorts(ctx)
		}()
		go func() {
			defer wg.Done()
			client, err := docker.NewClient()
			if err != nil {
				return
			}
			dockerMaps, _ = docker.MapContainerPorts(ctx, client)
		}()

		wg.Wait()
		if scanErr != nil {
			return fmt.Errorf("can't read ports — try running with sudo for the full picture")
		}
		if dockerMaps != nil {
			docker.MergeDockerInfo(entries, dockerMaps)
			entries = docker.AddDockerOnlyPorts(entries, dockerMaps)
		}
	} else {
		entries, scanErr = s.ScanListeningPorts(ctx)
		if scanErr != nil {
			return fmt.Errorf("can't read ports — try running with sudo for the full picture")
		}
	}

	opts := scanner.ScanOptions{Port: scanPort, Filter: scanFilter}
	if scanRange != "" {
		r, err := parseRange(scanRange)
		if err != nil {
			return err
		}
		opts.PortRange = r
	}

	entries = scanner.FilterEntries(entries, opts)
	scanner.SortByPort(entries)

	if scanProfile {
		output.RenderProfile(os.Stdout, entries)
		return nil
	}

	if quiet {
		for i := range entries {
			fmt.Fprintf(os.Stdout, "%d\t%d\t%s\n", entries[i].Port, entries[i].PID, entries[i].ProcessName)
		}
		return nil
	}
	if jsonOutput {
		return output.RenderJSON(os.Stdout, entries)
	}
	if plainOutput {
		return output.RenderPlain(os.Stdout, entries)
	}

	if err := output.RenderTable(os.Stdout, entries, scanDocker); err != nil {
		return err
	}

	// Smart suggestions after the table.
	output.PrintSuggestions(os.Stdout, entries)
	return nil
}

func parseRange(s string) ([2]uint16, error) {
	parts := strings.SplitN(s, "-", 2)
	if len(parts) != 2 {
		return [2]uint16{}, fmt.Errorf("that port range doesn't look right — expected something like 8000-9000")
	}
	low, err := strconv.ParseUint(strings.TrimSpace(parts[0]), 10, 16)
	if err != nil {
		return [2]uint16{}, fmt.Errorf("bad start port in range %q", s)
	}
	high, err := strconv.ParseUint(strings.TrimSpace(parts[1]), 10, 16)
	if err != nil {
		return [2]uint16{}, fmt.Errorf("bad end port in range %q", s)
	}
	if low > high {
		return [2]uint16{}, fmt.Errorf("start port %d is bigger than end port %d — did you flip them?", low, high)
	}
	return [2]uint16{uint16(low), uint16(high)}, nil
}
