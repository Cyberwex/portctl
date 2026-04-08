package main

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/Cyberwex/portctl/internal/killer"
	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/spf13/cobra"
)

var killCmd = &cobra.Command{
	Use:   "kill <port> [port...]",
	Short: "Free up ports by killing the process on them",
	Long: `Terminate the process listening on one or more ports.

Always shows you what's about to die and asks for confirmation,
because nobody wants to accidentally nuke their database.`,
	Example: `  portctl kill 3000
  portctl kill 3000 8080 4200
  portctl kill --dry-run 3000
  portctl kill --force 3000
  portctl kill --yes 3000`,
	Args: cobra.MinimumNArgs(1),
	RunE: runKill,
}

var (
	killForce  bool
	killDryRun bool
	killYes    bool
)

func init() {
	killCmd.Flags().BoolVarP(&killForce, "force", "F", false, "SIGKILL immediately (no grace period)")
	killCmd.Flags().BoolVar(&killDryRun, "dry-run", false, "Show what would be killed, then stop")
	killCmd.Flags().BoolVarP(&killYes, "yes", "y", false, "Skip confirmation")
	rootCmd.AddCommand(killCmd)
}

func runKill(_ *cobra.Command, args []string) error {
	ctx := context.Background()
	s := scanner.NewPortScanner()
	k := killer.NewProcessKiller(s)

	ports, err := parsePorts(args)
	if err != nil {
		return err
	}

	entries, err := s.ScanListeningPorts(ctx)
	if err != nil {
		return fmt.Errorf("can't read ports — try running with sudo for the full picture")
	}

	var targets []scanner.PortEntry
	for _, port := range ports {
		for i := range entries {
			if entries[i].Port == port {
				targets = append(targets, entries[i])
				break
			}
		}
	}

	if len(targets) == 0 {
		fmt.Fprintln(os.Stderr, "Nothing listening on those ports.")
		return nil
	}

	if killDryRun {
		fmt.Println("Would kill:")
		for i := range targets {
			fmt.Printf("  %s\n", killer.FormatTarget(&targets[i]))
		}
		return nil
	}

	if !killYes {
		confirmed, err := killer.ConfirmKill(os.Stdin, os.Stdout, targets)
		if err != nil {
			return fmt.Errorf("couldn't read your answer: %w", err)
		}
		if !confirmed {
			fmt.Fprintln(os.Stderr, "Aborted.")
			return nil
		}
	}

	for i := range targets {
		if err := k.KillByPID(targets[i].PID, killForce); err != nil {
			fmt.Fprintf(os.Stderr, "couldn't kill %s: %v\n", killer.FormatTarget(&targets[i]), err)
			continue
		}
		if !quiet {
			fmt.Printf("Killed %s\n", killer.FormatTarget(&targets[i]))
		}
	}

	return nil
}

func parsePorts(args []string) ([]uint16, error) {
	ports := make([]uint16, 0, len(args))
	for _, arg := range args {
		p, err := strconv.ParseUint(arg, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("%q isn't a valid port number (expected 0-65535)", arg)
		}
		ports = append(ports, uint16(p))
	}
	return ports, nil
}
