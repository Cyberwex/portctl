package killer

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/Cyberwex/portctl/internal/scanner"
)

// ConfirmKill prompts the user to confirm killing the given entries.
// Returns true if the user confirms, false otherwise.
func ConfirmKill(r io.Reader, w io.Writer, entries []scanner.PortEntry) (bool, error) {
	fmt.Fprintln(w, "The following processes will be killed:")
	fmt.Fprintln(w)
	for i := range entries {
		fmt.Fprintf(w, "  %s\n", FormatTarget(&entries[i]))
	}
	fmt.Fprintln(w)
	fmt.Fprint(w, "Continue? [y/N] ")

	reader := bufio.NewReader(r)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false, fmt.Errorf("reading confirmation: %w", err)
	}

	answer := strings.TrimSpace(strings.ToLower(line))
	return answer == "y" || answer == "yes", nil
}
