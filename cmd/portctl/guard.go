package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Cyberwex/portctl/internal/guard"
	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/spf13/cobra"
)

var guardCmd = &cobra.Command{
	Use:   "guard",
	Short: "Background watchdog for port conflicts",
	Long: `Run a daemon that monitors your ports and sends a desktop notification
when something unexpected happens — like a different process stealing
a port you were using.`,
}

var guardStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the guard daemon",
	Example: `  portctl guard start
  portctl guard start --ports 3000,8080,5432
  portctl guard start --interval 10s`,
	RunE: runGuardStart,
}

var guardStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the guard daemon",
	RunE:  runGuardStop,
}

var guardStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Is the guard running?",
	RunE:  runGuardStatus,
}

var guardLogsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Show recent guard events",
	RunE:  runGuardLogs,
}

var (
	guardInterval time.Duration
	guardPorts    string
	guardFg       bool
	guardLogTail  int
)

func init() {
	guardStartCmd.Flags().DurationVarP(&guardInterval, "interval", "i", 5*time.Second, "Poll interval")
	guardStartCmd.Flags().StringVar(&guardPorts, "ports", "", "Ports to watch (comma-separated, empty = all)")
	guardStartCmd.Flags().BoolVar(&guardFg, "foreground", false, "Run in foreground instead of daemonizing")
	guardLogsCmd.Flags().IntVarP(&guardLogTail, "tail", "n", 50, "Number of lines to show")

	guardCmd.AddCommand(guardStartCmd, guardStopCmd, guardStatusCmd, guardLogsCmd)
	rootCmd.AddCommand(guardCmd)
}

func runGuardStart(_ *cobra.Command, _ []string) error {
	if running, pid := guard.IsRunning(); running {
		return fmt.Errorf("guard is already running (PID %d)", pid)
	}

	ports := parseGuardPorts(guardPorts)

	if guardFg {
		s := scanner.NewPortScanner()
		return guard.RunDaemon(context.Background(), s, ports, guardInterval, true)
	}

	// Re-exec ourselves with --foreground to daemonize.
	args := []string{"guard", "start", "--foreground", "--interval", guardInterval.String()}
	if guardPorts != "" {
		args = append(args, "--ports", guardPorts)
	}

	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("can't find our own binary: %w", err)
	}

	cmd := exec.Command(execPath, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start guard: %w", err)
	}
	_ = cmd.Process.Release()

	time.Sleep(200 * time.Millisecond)

	if _, pid := guard.IsRunning(); pid > 0 {
		fmt.Printf("Guard started (PID %d, watching %s)\n", pid, fmtPorts(ports))
	} else {
		fmt.Println("Guard started in background.")
	}
	return nil
}

func runGuardStop(_ *cobra.Command, _ []string) error {
	if err := guard.Stop(); err != nil {
		return err
	}
	fmt.Println("Guard stopped.")
	return nil
}

func runGuardStatus(_ *cobra.Command, _ []string) error {
	running, pid := guard.IsRunning()
	if !running {
		fmt.Println("Guard is not running.")
		return nil
	}
	fmt.Printf("Guard is running (PID %d)\n", pid)
	fmt.Printf("  pid file: %s\n", guard.PIDPath())
	fmt.Printf("  log file: %s\n", guard.LogPath())
	return nil
}

func runGuardLogs(_ *cobra.Command, _ []string) error {
	lines, err := guard.ReadLogTail(guard.LogPath(), guardLogTail)
	if err != nil {
		return fmt.Errorf("can't read logs: %w", err)
	}
	if len(lines) == 0 {
		fmt.Println("No log entries yet.")
		return nil
	}
	for _, line := range lines {
		fmt.Println(line)
	}
	return nil
}

func parseGuardPorts(s string) []uint16 {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	ports := make([]uint16, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		n, err := strconv.ParseUint(p, 10, 16)
		if err != nil {
			continue
		}
		ports = append(ports, uint16(n))
	}
	return ports
}

func fmtPorts(ports []uint16) string {
	if len(ports) == 0 {
		return "all ports"
	}
	parts := make([]string, len(ports))
	for i, p := range ports {
		parts[i] = strconv.FormatUint(uint64(p), 10)
	}
	return strings.Join(parts, ", ")
}
