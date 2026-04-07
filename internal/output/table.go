// Package output provides formatters for displaying port scan results.
package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/Cyberwex/portctl/internal/scanner"
)

// RenderTable writes port entries as a formatted ASCII table to w.
// When showDocker is true, an additional DOCKER column is included.
func RenderTable(w io.Writer, entries []scanner.PortEntry, showDocker bool) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)

	header := "PORT\tPROTO\tPID\tPROCESS\tUSER\tLOCAL_ADDR\tSTATE\tUPTIME"
	sep := 100
	if showDocker {
		header += "\tDOCKER"
		sep = 120
	}
	fmt.Fprintln(tw, header)
	fmt.Fprintln(tw, strings.Repeat("-", sep))

	for i := range entries {
		e := &entries[i]
		localAddr := e.LocalAddr
		if localAddr == "" {
			localAddr = "*"
		}
		user := e.User
		if user == "" {
			user = "-"
		}
		row := fmt.Sprintf("%d\t%s\t%d\t%s\t%s\t%s\t%s\t%s",
			e.Port,
			e.Proto,
			e.PID,
			e.DisplayName(),
			user,
			localAddr,
			e.State,
			e.UptimeString(),
		)
		if showDocker {
			docker := e.Docker
			if docker == "" {
				docker = "\u2014"
			}
			row += "\t" + docker
		}
		fmt.Fprintln(tw, row)
	}

	return tw.Flush()
}
