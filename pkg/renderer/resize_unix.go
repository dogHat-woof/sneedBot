//go:build !windows

// resize_unix.go implements asynchronous terminal window resize detection
// via POSIX SIGWINCH signal notifications on Unix-based operating systems.

package renderer

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// WatchResize listens for SIGWINCH OS signals on Unix systems
func (r *TerminalRenderer) WatchResize(ctx context.Context, onResize func(w, h int)) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGWINCH)
	defer signal.Stop(sigChan)

	for {
		select {
		case <-ctx.Done():
			return
		case <-sigChan:
			w, h := r.UpdateSize()

			// Thread-safe clear screen and diff state wipe
			r.ClearScreen()

			if onResize != nil {
				onResize(w, h)
			}
		}
	}
}
