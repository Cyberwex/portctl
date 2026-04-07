package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/Cyberwex/portctl/internal/scanner"
)

// RenderJSON writes port entries as JSON to w.
func RenderJSON(w io.Writer, entries []scanner.PortEntry) error {
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}
