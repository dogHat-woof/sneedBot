// Package save provides atomic save slot persistence, automated backup handling,
// save slot metadata previewing, and configuration management for save directories.
package save

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// AppConfig stores persistent application-level configuration such as the save directory.
type AppConfig struct {
	SaveDir string `json:"save_dir"`
}

// Config file locations
const (
	ConfigFileName      = "config.json"
	LocalConfigFileName = ".sneedbot.json"
	DefaultSaveSubdir   = "saves"
)

// GetDefaultConfigDir returns the standard user configuration directory for sneedBot (~/.sneedbot).
func GetDefaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".sneedbot"), nil
}

// GetConfigPath returns the path to the active config file.
// It prioritizes SNEEDBOT_CONFIG env var if set, then local .sneedbot.json,
// then ~/.sneedbot/config.json (falling back to .sneedbot.json if ~/.sneedbot is unwritable).
func GetConfigPath() string {
	if custom := os.Getenv("SNEEDBOT_CONFIG"); custom != "" {
		return custom
	}
	if _, err := os.Stat(LocalConfigFileName); err == nil {
		return LocalConfigFileName
	}
	dir, err := GetDefaultConfigDir()
	if err == nil {
		if mkErr := os.MkdirAll(dir, 0o755); mkErr == nil {
			return filepath.Join(dir, ConfigFileName)
		}
	}
	return LocalConfigFileName
}

// LoadAppConfig reads the persisted application configuration if it exists.
func LoadAppConfig() (*AppConfig, error) {
	path := GetConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// SaveAppConfig persists the application configuration to disk.
func SaveAppConfig(cfg *AppConfig) error {
	path := GetConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// ExpandPath expands leading ~ to user's home directory and cleans the path.
func ExpandPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "~/") || path == "~" {
		home, err := os.UserHomeDir()
		if err == nil {
			if path == "~" {
				path = home
			} else {
				path = filepath.Join(home, path[2:])
			}
		}
	} else if strings.HasPrefix(path, "~\\") {
		home, err := os.UserHomeDir()
		if err == nil {
			path = filepath.Join(home, path[2:])
		}
	}
	return filepath.Clean(path)
}

// ValidateAndPrepareSaveDir ensures the directory exists and is writable.
func ValidateAndPrepareSaveDir(dir string) error {
	expanded := ExpandPath(dir)
	if expanded == "" {
		return fmt.Errorf("save directory path cannot be empty")
	}
	if err := os.MkdirAll(expanded, 0o755); err != nil {
		return fmt.Errorf("failed creating save directory %s: %w", expanded, err)
	}

	// Probe write permission by creating and removing a temporary test file
	probeFile := filepath.Join(expanded, fmt.Sprintf(".write_test_%d.tmp", os.Getpid()))
	f, err := os.OpenFile(probeFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("save directory %s is not writable: %w", expanded, err)
	}
	_ = f.Close()
	_ = os.Remove(probeFile)

	return nil
}

// IsTerminal checks whether the provided file is an interactive terminal character device.
func IsTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}

// PromptFirstStartSaveDir prompts the user interactively on first start to specify their save directory.
// If the user inputs an empty line or input is non-interactive, it defaults to ./saves.
func PromptFirstStartSaveDir(in io.Reader, out io.Writer) (string, error) {
	defaultDir := filepath.Join(".", DefaultSaveSubdir)

	// Check if in is an *os.File and if it is an interactive terminal
	if f, ok := in.(*os.File); ok {
		if !IsTerminal(f) {
			_ = ValidateAndPrepareSaveDir(defaultDir)
			_ = SaveAppConfig(&AppConfig{SaveDir: defaultDir})
			return defaultDir, nil
		}
	}

	if out == nil {
		out = os.Stdout
	}
	if in == nil {
		in = os.Stdin
	}

	reader := bufio.NewReader(in)

	fmt.Fprintln(out, "============================================================")
	fmt.Fprintln(out, "                  Welcome to sneedBot!")
	fmt.Fprintln(out, "============================================================")
	fmt.Fprintln(out, "No save directory is currently configured.")
	fmt.Fprintln(out, "Where would you like to store your character save files?")
	fmt.Fprintln(out, "(e.g., ./saves, ~/OneDrive/sneed_saves, or press Enter for default)")
	fmt.Fprintln(out, "")
	fmt.Fprintf(out, "Save directory [default: %s]: ", defaultDir)

	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		_ = ValidateAndPrepareSaveDir(defaultDir)
		_ = SaveAppConfig(&AppConfig{SaveDir: defaultDir})
		return defaultDir, nil
	}

	chosen := strings.TrimSpace(line)
	if chosen == "" || chosen == "./" {
		chosen = defaultDir
	}

	expanded := ExpandPath(chosen)
	if err := ValidateAndPrepareSaveDir(expanded); err != nil {
		fmt.Fprintf(out, "Warning: %v. Falling back to default: %s\n", err, defaultDir)
		expanded = defaultDir
		_ = ValidateAndPrepareSaveDir(expanded)
	}

	_ = SaveAppConfig(&AppConfig{SaveDir: expanded})
	fmt.Fprintf(out, "✓ Save directory configured: %s\n", expanded)
	fmt.Fprintln(out, "Starting sneedBot...")
	fmt.Fprintln(out, "")

	return expanded, nil
}

// ResolveSaveDir resolves the effective save directory according to the priority hierarchy:
// 1. CLI flag (--save-dir / -s): explicit override
// 2. Environment variable (SNEEDBOT or NFSNEED)
// 3. Persisted AppConfig (~/.sneedbot/config.json or .sneedbot.json)
// 4. Interactive first-start prompt (or default ./saves if non-interactive)
func ResolveSaveDir(cliFlag string, in io.Reader, out io.Writer) (string, error) {
	// 1. CLI Flag override
	if strings.TrimSpace(cliFlag) != "" {
		expanded := ExpandPath(cliFlag)
		if err := ValidateAndPrepareSaveDir(expanded); err != nil {
			return "", err
		}
		// Persist flag choice so future runs without switch also remember it
		_ = SaveAppConfig(&AppConfig{SaveDir: expanded})
		return expanded, nil
	}

	// 2. Environment variables: SNEEDBOT or NFSNEED
	envPath := os.Getenv("SNEEDBOT")
	if envPath == "" {
		envPath = os.Getenv("NFSNEED")
	}
	if envPath != "" {
		expanded := ExpandPath(envPath)
		// If envPath doesn't end in saves, append saves subdir
		if filepath.Base(expanded) != DefaultSaveSubdir {
			expanded = filepath.Join(expanded, DefaultSaveSubdir)
		}
		if err := ValidateAndPrepareSaveDir(expanded); err != nil {
			return "", err
		}
		return expanded, nil
	}

	// 3. Persisted AppConfig
	if cfg, err := LoadAppConfig(); err == nil && cfg != nil && strings.TrimSpace(cfg.SaveDir) != "" {
		expanded := ExpandPath(cfg.SaveDir)
		if err := ValidateAndPrepareSaveDir(expanded); err == nil {
			return expanded, nil
		}
	}

	// 4. First Start: prompt user
	return PromptFirstStartSaveDir(in, out)
}
