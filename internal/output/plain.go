package output

import (
	"fmt"
	"io"

	"github.com/Cyberwex/portctl/internal/scanner"
)

// RenderPlain writes port entries in a script-friendly format: one line per entry,
// tab-separated, no headers, no decoration. Fields: port, proto, pid, process, user, addr, state.
func RenderPlain(w io.Writer, entries []scanner.PortEntry) error {
	for i := range entries {
		e := &entries[i]
		addr := e.LocalAddr
		if addr == "" {
			addr = "*"
		}
		_, err := fmt.Fprintf(w, "%d\t%s\t%d\t%s\t%s\t%s\t%s\n",
			e.Port, e.Proto, e.PID, e.DisplayName(), e.User, addr, e.State)
		if err != nil {
			return err
		}
	}
	return nil
}
