package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Cyberwex/portctl/internal/scanner"
)

// FilterModel holds the state of the inline filter bar.
type FilterModel struct {
	Input  string
	Active bool
}

// Apply returns only entries matching the filter text.
// Matches against port number (prefix) or process name (substring, case-insensitive).
func (f *FilterModel) Apply(entries []scanner.PortEntry) []scanner.PortEntry {
	if f.Input == "" {
		return entries
	}

	q := strings.ToLower(f.Input)
	result := make([]scanner.PortEntry, 0, len(entries))
	for i := range entries {
		e := &entries[i]
		portStr := strconv.FormatUint(uint64(e.Port), 10)
		if strings.HasPrefix(portStr, f.Input) {
			result = append(result, *e)
			continue
		}
		if strings.Contains(strings.ToLower(e.DisplayName()), q) {
			result = append(result, *e)
			continue
		}
		if strings.Contains(strings.ToLower(e.Docker), q) {
			result = append(result, *e)
			continue
		}
	}
	return result
}

// View renders the filter bar.
func (f *FilterModel) View(totalCount, matchCount int) string {
	if !f.Active {
		return ""
	}

	prompt := filterPromptStyle.Render("/")
	input := f.Input
	cursor := filterPromptStyle.Render("_")
	count := filterCountStyle.Render(fmt.Sprintf("  %d/%d", matchCount, totalCount))

	return filterBarStyle.Render(prompt + input + cursor + count)
}
