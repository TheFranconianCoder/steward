// Package gui adapts GUI workflow events to the stdio protocol read by the
// tray supervisor.
package gui

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
)

// Event is one JSON line written to stdout for the tray process.
type Event struct {
	Event string `json:"event"`
	Count int    `json:"count,omitempty"`
}

// StdioNotifier emits workflow events as JSON lines.
type StdioNotifier struct {
	mu  sync.Mutex
	out io.Writer
}

// NewStdioNotifier writes events to standard output.
func NewStdioNotifier() *StdioNotifier {
	return &StdioNotifier{out: os.Stdout}
}

func (n *StdioNotifier) emit(event Event) {
	blob, err := json.Marshal(event)
	if err != nil {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	//nolint:errcheck // stdout event stream has no recovery path
	_, _ = fmt.Fprintln(n.out, string(blob))
}

// UpdatesAvailable reports that update state changed.
func (n *StdioNotifier) UpdatesAvailable(count int) {
	n.emit(Event{Event: "updates", Count: count})
}

// UpdaterRestarting reports that the native updater is about to relaunch.
func (n *StdioNotifier) UpdaterRestarting() {
	n.emit(Event{Event: "updater-restarting"})
}

// UpdaterRestartFailed reports that the native updater restart failed.
func (n *StdioNotifier) UpdaterRestartFailed() {
	n.emit(Event{Event: "updater-restart-failed"})
}
