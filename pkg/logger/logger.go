// Package logger provides structured application and debug logging utilizing Go's log/slog package.
package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

// Config holds setup parameters for logging
type Config struct {
	DebugMode bool
	BasePath  string
}

// Result holds the configured logger and cleanup function
type LoggerResult struct {
	Logger *slog.Logger
	Closer func() error
}

// Setup initializes structured logging safely.
func Setup(cfg Config) (LoggerResult, error) {
	// Default: Silent no-op logger if debug mode is disabled
	if !cfg.DebugMode {
		handler := slog.NewTextHandler(io.Discard, nil)
		return LoggerResult{
			Logger: slog.New(handler),
			Closer: func() error { return nil }, // No-op cleanup
		}, nil
	}

	// Debug mode enabled: Create file target
	logPath := filepath.Join(cfg.BasePath, "sneedBot.log")
	file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return LoggerResult{}, err
	}

	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	handler := slog.NewTextHandler(file, opts)

	return LoggerResult{
		Logger: slog.New(handler),
		Closer: file.Close, // Safe close handle
	}, nil
}
