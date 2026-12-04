package save

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExpandPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("Failed getting home dir: %v", err)
	}

	appDir := GetAppDir()

	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"~", home},
		{"~/OneDrive/sneed_saves", filepath.Join(home, "OneDrive", "sneed_saves")},
		{"./saves", filepath.Join(appDir, "saves")},
		{"saves", filepath.Join(appDir, "saves")},
		{"/var/tmp/sneed", "/var/tmp/sneed"},
	}

	for _, tt := range tests {
		got := ExpandPath(tt.input)
		// Clean both for comparison
		cleanedExpected := filepath.Clean(tt.expected)
		if tt.input == "" {
			cleanedExpected = ""
		}
		if got != cleanedExpected {
			t.Errorf("ExpandPath(%q) = %q; want %q", tt.input, got, cleanedExpected)
		}
	}
}

func TestValidateAndPrepareSaveDir(t *testing.T) {
	tempDir := t.TempDir()
	target := filepath.Join(tempDir, "custom", "nested", "saves")

	if err := ValidateAndPrepareSaveDir(target); err != nil {
		t.Fatalf("ValidateAndPrepareSaveDir failed on valid path: %v", err)
	}

	// Verify directory exists
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		t.Fatalf("Target directory was not created: %v", err)
	}

	// Empty path should return error
	if err := ValidateAndPrepareSaveDir(""); err == nil {
		t.Errorf("Expected error for empty save directory path")
	}
}

func TestAppConfigPersistence(t *testing.T) {
	tempDir := t.TempDir()
	cfgPath := filepath.Join(tempDir, "test_config.json")
	t.Setenv("SNEEDBOT_CONFIG", cfgPath)

	cfg := &AppConfig{
		SaveDir: filepath.Join(tempDir, "my_saves"),
	}

	if err := SaveAppConfig(cfg); err != nil {
		t.Fatalf("SaveAppConfig failed: %v", err)
	}

	loaded, err := LoadAppConfig()
	if err != nil {
		t.Fatalf("LoadAppConfig failed: %v", err)
	}

	if loaded.SaveDir != cfg.SaveDir {
		t.Errorf("Loaded SaveDir = %q; want %q", loaded.SaveDir, cfg.SaveDir)
	}
}

func TestPromptFirstStartSaveDir(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("SNEEDBOT_CONFIG", filepath.Join(tempDir, "test_config.json"))

	// Case 1: User enters empty string (presses Enter) -> defaults to ./saves
	inBuf1 := bytes.NewBufferString("\n")
	outBuf1 := &bytes.Buffer{}
	dir1, err := PromptFirstStartSaveDir(inBuf1, outBuf1)
	if err != nil {
		t.Fatalf("PromptFirstStartSaveDir failed: %v", err)
	}
	expectedDefault := DefaultSaveDir()
	if dir1 != expectedDefault {
		t.Errorf("Expected default %q, got %q", expectedDefault, dir1)
	}

	// Case 2: User enters custom path
	customTarget := filepath.Join(tempDir, "user_onedrive_saves")
	inBuf2 := bytes.NewBufferString(customTarget + "\n")
	outBuf2 := &bytes.Buffer{}
	dir2, err := PromptFirstStartSaveDir(inBuf2, outBuf2)
	if err != nil {
		t.Fatalf("PromptFirstStartSaveDir with custom path failed: %v", err)
	}
	if dir2 != customTarget {
		t.Errorf("Expected %q, got %q", customTarget, dir2)
	}

	// Verify custom directory was created on disk
	if info, err := os.Stat(customTarget); err != nil || !info.IsDir() {
		t.Errorf("Custom save directory was not created: %v", err)
	}
}

func TestResolveSaveDirHierarchy(t *testing.T) {
	tempDir := t.TempDir()
	cfgPath := filepath.Join(tempDir, "hierarchy_config.json")
	t.Setenv("SNEEDBOT_CONFIG", cfgPath)

	// 1. CLI flag takes top priority
	flagDir := filepath.Join(tempDir, "flag_saves")
	resFlag, err := ResolveSaveDir(flagDir, nil, nil)
	if err != nil {
		t.Fatalf("ResolveSaveDir with CLI flag failed: %v", err)
	}
	if resFlag != flagDir {
		t.Errorf("Expected CLI flag dir %q, got %q", flagDir, resFlag)
	}

	// 2. SNEEDBOT environment variable takes precedence over config
	envDir := filepath.Join(tempDir, "env_base")
	t.Setenv("SNEEDBOT", envDir)
	resEnv, err := ResolveSaveDir("", nil, nil)
	if err != nil {
		t.Fatalf("ResolveSaveDir with SNEEDBOT failed: %v", err)
	}
	expectedEnvSave := filepath.Join(envDir, DefaultSaveSubdir)
	if resEnv != expectedEnvSave {
		t.Errorf("Expected env save dir %q, got %q", expectedEnvSave, resEnv)
	}
	t.Setenv("SNEEDBOT", "")

	// 3. Persisted config takes precedence when no flag or env var is present
	configDir := filepath.Join(tempDir, "persisted_saves")
	_ = SaveAppConfig(&AppConfig{SaveDir: configDir})

	resConfig, err := ResolveSaveDir("", nil, nil)
	if err != nil {
		t.Fatalf("ResolveSaveDir with persisted config failed: %v", err)
	}
	if resConfig != configDir {
		t.Errorf("Expected config save dir %q, got %q", configDir, resConfig)
	}

	// 4. First start prompt when no config, no env, and no flag
	_ = os.Remove(cfgPath)
	in := strings.NewReader("\n")
	out := &bytes.Buffer{}
	resFirstStart, err := ResolveSaveDir("", in, out)
	if err != nil {
		t.Fatalf("ResolveSaveDir first start prompt failed: %v", err)
	}
	expectedFirst := DefaultSaveDir()
	if resFirstStart != expectedFirst {
		t.Errorf("Expected first start default %q, got %q", expectedFirst, resFirstStart)
	}
}

func TestGetAppDirBinaryRelativeResolution(t *testing.T) {
	// Scenario: Binary is located at /one/two/sneedBot.
	// User runs from /one as `./two/sneedBot`.
	// Relative path `./saves` or `saves` must resolve to `/one/two/saves`.
	fakeAppDir := filepath.Join(string(filepath.Separator), "one", "two")
	SetAppDirOverride(fakeAppDir)
	defer SetAppDirOverride("")

	expectedSaveDir := filepath.Join(fakeAppDir, "saves")

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("Failed getting home dir: %v", err)
	}
	expectedDefaultDir := defaultSaveDirForOS(runtime.GOOS, home)
	if defaultDir := DefaultSaveDir(); defaultDir != expectedDefaultDir {
		t.Errorf("DefaultSaveDir() = %q; want %q", defaultDir, expectedDefaultDir)
	}

	// Explicitly verify macOS and Linux default to ~/.local/share/sneedBot/saves
	wantUnix := filepath.Join(home, ".local", "share", "sneedBot", "saves")
	if got := defaultSaveDirForOS("darwin", home); got != wantUnix {
		t.Errorf("defaultSaveDirForOS(darwin) = %q; want %q", got, wantUnix)
	}
	if got := defaultSaveDirForOS("linux", home); got != wantUnix {
		t.Errorf("defaultSaveDirForOS(linux) = %q; want %q", got, wantUnix)
	}
	wantOther := filepath.Join(home, ".local", "sneedBot", "saves")
	if got := defaultSaveDirForOS("windows", home); got != wantOther {
		t.Errorf("defaultSaveDirForOS(windows) = %q; want %q", got, wantOther)
	}

	if resolved := ExpandPath("./saves"); resolved != expectedSaveDir {
		t.Errorf("ExpandPath(\"./saves\") = %q; want %q", resolved, expectedSaveDir)
	}

	if resolved := ExpandPath("saves"); resolved != expectedSaveDir {
		t.Errorf("ExpandPath(\"saves\") = %q; want %q", resolved, expectedSaveDir)
	}
}

func TestAutocompleteDirPath(t *testing.T) {
	tempDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tempDir, "alpha_one"), 0o755)
	_ = os.MkdirAll(filepath.Join(tempDir, "alpha_two"), 0o755)
	_ = os.MkdirAll(filepath.Join(tempDir, "beta"), 0o755)
	_ = os.WriteFile(filepath.Join(tempDir, "beta_file.txt"), []byte("hi"), 0o644)

	// 1. Empty or ~ completes to ~/
	if c, _ := AutocompleteDirPath(""); c != "~/" {
		t.Errorf("AutocompleteDirPath(\"\") = %q; want \"~/\"", c)
	}
	if c, _ := AutocompleteDirPath("~"); c != "~/" {
		t.Errorf("AutocompleteDirPath(\"~\") = %q; want \"~/\"", c)
	}

	// 2. Unique match ignores files and adds trailing separator
	completed, matches := AutocompleteDirPath(filepath.Join(tempDir, "be"))
	wantBeta := filepath.Join(tempDir, "beta") + string(filepath.Separator)
	if completed != wantBeta || len(matches) != 1 || matches[0] != "beta/" {
		t.Errorf("AutocompleteDirPath(\"be\") = (%q, %v); want (%q, [beta/])", completed, matches, wantBeta)
	}

	// 3. Multiple matches completes longest common prefix and returns all candidates
	completed2, matches2 := AutocompleteDirPath(filepath.Join(tempDir, "al"))
	wantLCP := filepath.Join(tempDir, "alpha_")
	if completed2 != wantLCP || len(matches2) != 2 {
		t.Errorf("AutocompleteDirPath(\"al\") = (%q, %v); want (%q, 2 matches)", completed2, matches2, wantLCP)
	}
}
