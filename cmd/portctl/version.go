package main

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version and build info",
	Example: `  portctl version
  portctl version --short
  portctl version --json`,
	Run: runVersion,
}

var versionShort bool

func init() {
	versionCmd.Flags().BoolVar(&versionShort, "short", false, "Just the version number")
	rootCmd.AddCommand(versionCmd)
}

func runVersion(_ *cobra.Command, _ []string) {
	if versionShort {
		fmt.Println(version)
		return
	}
	if jsonOutput {
		fmt.Printf(`{"version":%q,"commit":%q,"build_date":%q,"go":%q,"os":%q,"arch":%q}`+"\n",
			version, commit, buildDate, runtime.Version(), runtime.GOOS, runtime.GOARCH)
		return
	}
	fmt.Printf("portctl %s (%s) built %s\n", version, commit, buildDate)
	fmt.Printf("  go:      %s\n", runtime.Version())
	fmt.Printf("  os/arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
}
