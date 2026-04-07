package guard

import (
	"fmt"
	"io"
	"time"
)

// Notifier logs events and optionally pops a desktop notification.
type Notifier struct {
	Log    io.Writer
	Notify bool
}

func NewNotifier(log io.Writer, notify bool) *Notifier {
	return &Notifier{Log: log, Notify: notify}
}

func (n *Notifier) Handle(ev Event) {
	msg := ev.String()
	fmt.Fprintf(n.Log, "[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)

	if n.Notify {
		// Best-effort — if the notification fails, the log still has it.
		_ = SendNotification("portctl guard", msg)
	}
}
