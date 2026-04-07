//go:build linux

package guard

import (
	"fmt"
	"os/exec"
)

// SendNotification sends a desktop notification using notify-send on Linux.
// Falls back to logging if notify-send is not available.
func SendNotification(title, message string) error {
	path, err := exec.LookPath("notify-send")
	if err != nil {
		return fmt.Errorf("notify-send not found (install libnotify-bin): %w", err)
	}
	cmd := exec.Command(path, title, message)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("notify-send failed: %w", err)
	}
	return nil
}
