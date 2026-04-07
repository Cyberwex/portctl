//go:build darwin

package guard

import (
	"fmt"
	"os/exec"
)

// SendNotification sends a desktop notification using osascript on macOS.
func SendNotification(title, message string) error {
	script := fmt.Sprintf(`display notification %q with title %q`, message, title)
	cmd := exec.Command("osascript", "-e", script)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("osascript notification failed: %w", err)
	}
	return nil
}
