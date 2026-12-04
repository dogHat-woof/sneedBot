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
	"runtime"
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

// appDirOverride allows unit tests or tooling to specify a mock application root directory.
var appDirOverride string

// SetAppDirOverride sets or clears the application root directory override for testing.
func SetAppDirOverride(dir string) {
	appDirOverride = dir
}

// GetAppDir returns the directory where the sneedBot binary executable resides.
// If running under 'go run' or 'go test' (inside a temporary build folder), it falls
// back to the current working directory.
func GetAppDir() string {
	if appDirOverride != "" {
		return appDirOverride
	}
	exe, err := os.Executable()
	if err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		dir := filepath.Dir(exe)
		// Check if running from a temporary build folder (e.g. go run or go test)
		tmpDir := os.TempDir()
		if resolvedTmp, err := filepath.EvalSymlinks(tmpDir); err == nil {
			tmpDir = resolvedTmp
		}
		if !strings.Contains(dir, "go-build") && !strings.HasPrefix(dir, tmpDir) && !strings.HasPrefix(dir, os.TempDir()) {
			return dir
		}
	}
	wd, err := os.Getwd()
	if err == nil {
		return wd
	}
	return "."
}

func defaultSaveDirForOS(goos, home string) string {
	if home != "" {
		if goos == "darwin" || goos == "linux" {
			return filepath.Join(home, ".local", "share", "sneedBot", DefaultSaveSubdir)
		}
		return filepath.Join(home, ".local", "sneedBot", DefaultSaveSubdir)
	}
	return filepath.Join(GetAppDir(), DefaultSaveSubdir)
}

// DefaultSaveDir returns the canonical default save directory
// (~/.local/share/sneedBot/saves on macOS and Linux, ~/.local/sneedBot/saves elsewhere),
// falling back to the application folder if the home directory cannot be determined.
func DefaultSaveDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	return defaultSaveDirForOS(runtime.GOOS, home)
}

// CollapseHomePath replaces the user's home directory prefix with ~ for clean, compact display.
func CollapseHomePath(path string) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		if path == home {
			return "~"
		}
		if strings.HasPrefix(path, home+string(filepath.Separator)) {
			return "~" + path[len(home):]
		}
	}
	return path
}

// ExpandPath expands leading ~ to user's home directory, and resolves relative paths
// anchored to the application directory to produce an unambiguous absolute path.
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
	} else if !filepath.IsAbs(path) {
		// Relative path: anchor to application directory
		path = filepath.Join(GetAppDir(), path)
	}
	return filepath.Clean(path)
}

// AutocompleteDirPath performs shell-style tab completion for directory paths.
// It returns the completed path string and any matching directory names (with trailing '/')
// when multiple candidates exist.
func AutocompleteDirPath(input string) (string, []string) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "~/", nil
	}
	if trimmed == "~" {
		return "~/", nil
	}

	hasTilde := strings.HasPrefix(trimmed, "~/") || strings.HasPrefix(trimmed, "~\\")
	trailingSep := strings.HasSuffix(trimmed, "/") || strings.HasSuffix(trimmed, string(filepath.Separator))

	expanded := ExpandPath(trimmed)
	var parentDir, prefix string
	if trailingSep {
		parentDir = expanded
		prefix = ""
	} else {
		parentDir = filepath.Dir(expanded)
		prefix = filepath.Base(expanded)
	}

	entries, err := os.ReadDir(parentDir)
	if err != nil {
		return input, nil
	}

	showHidden := strings.HasPrefix(prefix, ".")
	var exactMatches, ciMatches []string
	lowerPrefix := strings.ToLower(prefix)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !showHidden && strings.HasPrefix(name, ".") {
			continue
		}
		if strings.HasPrefix(name, prefix) {
			exactMatches = append(exactMatches, name)
		} else if strings.HasPrefix(strings.ToLower(name), lowerPrefix) {
			ciMatches = append(ciMatches, name)
		}
	}

	matches := exactMatches
	if len(matches) == 0 {
		matches = ciMatches
	}
	if len(matches) == 0 {
		return input, nil
	}

	formatResult := func(absPath string, addSep bool) string {
		res := absPath
		if hasTilde {
			res = CollapseHomePath(absPath)
		}
		if addSep && !strings.HasSuffix(res, string(filepath.Separator)) && !strings.HasSuffix(res, "/") {
			res += string(filepath.Separator)
		}
		return res
	}

	if len(matches) == 1 {
		completed := formatResult(filepath.Join(parentDir, matches[0]), true)
		return completed, []string{matches[0] + "/"}
	}

	// Longest common prefix across all matches
	lcp := matches[0]
	for _, m := range matches[1:] {
		maxLen := min(len(lcp), len(m))
		i := 0
		for i < maxLen && lcp[i] == m[i] {
			i++
		}
		lcp = lcp[:i]
	}

	displayMatches := make([]string, len(matches))
	for i, m := range matches {
		displayMatches[i] = m + "/"
	}

	if len(lcp) > len(prefix) {
		completed := formatResult(filepath.Join(parentDir, lcp), false)
		return completed, displayMatches
	}

	return input, displayMatches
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
// If the user inputs an empty line or input is non-interactive, it defaults to the application saves directory.
func PromptFirstStartSaveDir(in io.Reader, out io.Writer) (string, error) {
	defaultDir := DefaultSaveDir()
	displayDefault := CollapseHomePath(defaultDir)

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
	fmt.Fprintf(out, "(e.g., %s, ~/OneDrive/sneed_saves, or press Enter for default)\n", displayDefault)
	fmt.Fprintln(out, "")
	fmt.Fprintf(out, "Save directory [default: %s]: ", displayDefault)

	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		_ = ValidateAndPrepareSaveDir(defaultDir)
		_ = SaveAppConfig(&AppConfig{SaveDir: defaultDir})
		return defaultDir, nil
	}

	chosen := strings.TrimSpace(line)
	if chosen == "" || chosen == "./" || chosen == DefaultSaveSubdir || chosen == "./"+DefaultSaveSubdir {
		chosen = defaultDir
	}

	expanded := ExpandPath(chosen)
	if err := ValidateAndPrepareSaveDir(expanded); err != nil {
		fmt.Fprintf(out, "Warning: %v. Falling back to default: %s\n", err, displayDefault)
		expanded = defaultDir
		_ = ValidateAndPrepareSaveDir(expanded)
	}

	_ = SaveAppConfig(&AppConfig{SaveDir: expanded})
	fmt.Fprintf(out, "✓ Save directory configured: %s\n", CollapseHomePath(expanded))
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
