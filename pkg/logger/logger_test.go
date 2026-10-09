package logger

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoggerDisabled(t *testing.T) {
	tempDir := t.TempDir()
	res, err := Setup(Config{DebugMode: false, BasePath: tempDir})
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}
	defer func() { _ = res.Closer() }()

	res.Logger.Info("This should be discarded")

	// Verify no log file was created
	logFile := filepath.Join(tempDir, "sneedBot.log")
	if _, err := os.Stat(logFile); !os.IsNotExist(err) {
		t.Errorf("Expected log file not to exist when DebugMode is false")
	}
}

func TestLoggerEnabled(t *testing.T) {
	tempDir := t.TempDir()
	res, err := Setup(Config{DebugMode: true, BasePath: tempDir})
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	res.Logger.Info("Test log entry", "key", "value")
	_ = res.Closer()

	// Verify log file was created and contains entry
	logFile := filepath.Join(tempDir, "sneedBot.log")
	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read created log file: %v", err)
	}
	if len(content) == 0 {
		t.Errorf("Expected log file to have content")
	}
}
