//go:build windows

// resize_windows.go implements terminal dimension polling fallback
// for Windows consoles lacking native POSIX signal notifications.

package renderer

import (
	"context"
	"time"
)

// WatchResize polls terminal dimensions periodically on Windows
func (r *TerminalRenderer) WatchResize(ctx context.Context, onResize func(w, h int)) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.mu.Lock()
			oldW, oldH := r.width, r.height
			r.mu.Unlock()

			// Query current bounds
			newW, newH := r.UpdateSize()

			// ONLY clear screen and trigger onResize IF dimensions actually changed
			if newW != oldW || newH != oldH {
				r.ClearScreen()

				if onResize != nil {
					onResize(newW, newH)
				}
			}
		}
	}
}
