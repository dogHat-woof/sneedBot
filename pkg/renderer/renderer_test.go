package renderer

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func resetEmojiProbe() {
	emojiWidthMu.Lock()
	hasProbedWidths = false
	cprPartial = ""
	cprWindowEnd = time.Time{}
	emojiWidthMu.Unlock()
	std, vs16, extA := DetectDefaultEmojiProfile()
	SetEmojiProfile(std, vs16, extA)
}

func BenchmarkVisibleLen(b *testing.B) {
	line := "[10:14:15] 🗡️ \x1b[1;34mHero\x1b[0m sneeded \x1b[31mBird\x1b[0m for \x1b[32m10 dmg\x1b[0m (Bird HP: 0/14)"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = VisibleLen(line)
	}
}

func BenchmarkRenderFrame(b *testing.B) {
	var buf bytes.Buffer
	r := NewCustomRenderer(&buf, func() (int, int) {
		return 80, 24
	})
	frame1 := "Line 1: Status\nLine 2: Ready\nLine 3: Foo\n>>"
	frame2 := "Line 1: Status\nLine 2: Updated\nLine 3: Foo\n>>"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			r.RenderFrame(frame1)
		} else {
			r.RenderFrame(frame2)
		}
		buf.Reset()
	}
}

func TestVisibleLen(t *testing.T) {
	// Mode 1: 1-Cell Emojis (Antigravity / Web / IDE terminals)
	SetEmojiWidth(1)
	testsWidth1 := []struct {
		name  string
		input string
		want  int
	}{
		{"Plain ASCII", "Hello", 5},
		{"Empty string", "", 0},
		{"ANSI colored string", "\x1b[31mRed\x1b[0m", 3},
		{"ANSI bold colored string", "\x1b[1;34mBold Blue\x1b[0m", 9},
		{"CJK wide characters", "四川简州猫", 10},
		{"Mixed ASCII and CJK", "Hero 四川简州猫", 15},
		{"CJK with ANSI colors", "\x1b[32m四川简州猫\x1b[0m", 10},
		{"Standard emoji", "📊", 1},
		{"Compass emoji", "🧭", 1},
		{"Hourglass emoji", "⏳", 1},
		{"Text symbol with VS-16", "🗺️", 1},
		{"Stopwatch symbol with VS-16", "⏱️", 1},
		{"Combat dagger symbol with VS-16", "🗡️", 1},
		{"Resource loot emojis", "⛏️ 🪙 👑 🎟️", 7},
		{"Full location line with compass", "🧭 Current Location", 18},
		{"Combat attack line", "[10:14:15] 🗡️ Hero sneeded Bird for 10 dmg (Bird HP: 0/14)", 57},
		{"Combat miss line", "[10:14:15] 👾 💨 Hero missed Bird", 31},
	}

	for _, tt := range testsWidth1 {
		t.Run("W1_"+tt.name, func(t *testing.T) {
			got := VisibleLen(tt.input)
			if got != tt.want {
				t.Errorf("VisibleLen(%q) with EmojiWidth=1 = %d, want %d", tt.input, got, tt.want)
			}
		})
	}

	// Mode 2: 2-Cell Emojis (macOS Terminal.app / suckless ST / standard POSIX terminals)
	SetEmojiWidth(2)
	testsWidth2 := []struct {
		name  string
		input string
		want  int
	}{
		{"Standard emoji", "📊", 2},
		{"Compass emoji", "🧭", 2},
		{"Hourglass emoji", "⏳", 2},
		{"Combat dagger symbol with VS-16", "🗡️", 1}, // dagger is 1-cell in standard Unicode/POSIX
		{"Resource loot emojis", "⛏️ 🪙 👑 🎟️", 9},
		{"Full location line with compass", "🧭 Current Location", 19},
		{"Combat attack line", "[10:14:15] 🗡️ Hero sneeded Bird for 10 dmg (Bird HP: 0/14)", 57},
		{"Combat miss line", "[10:14:15] 👾 💨 Hero missed Bird", 33},
	}

	for _, tt := range testsWidth2 {
		t.Run("W2_"+tt.name, func(t *testing.T) {
			got := VisibleLen(tt.input)
			if got != tt.want {
				t.Errorf("VisibleLen(%q) with EmojiWidth=2 = %d, want %d", tt.input, got, tt.want)
			}
		})
	}

	// Mode 3: Tabby (2-cell standard emojis, 1-cell VS16 symbols, 1-cell Extended-A emojis like 🪙 and 🪨)
	SetEmojiProfile(2, 1, 1)
	testsTabby := []struct {
		name  string
		input string
		want  int
	}{
		{"Standard emoji", "📊", 2},
		{"Compass emoji", "🧭", 2},
		{"Coin Extended-A emoji", "🪙", 1},
		{"Rock Extended-A emoji", "🪨", 1},
		{"Crossed swords VS-16", "⚔️", 1},
		{"Pickaxe VS-16", "⛏️", 1},
		{"Ticket VS-16", "🎟️", 1},
		{"Dagger VS-16", "🗡️", 1},
		{"Whirlwind VS-16", "🌪️", 1},
		{"Comet VS-16", "☄️", 1},
		{"Medal VS-16", "🎖️", 1},
		{"Resource loot emojis", "⛏️ 🪙 👑 🎟️", 8},
		{"Session loot line", "Loot: ⛏️3  🪙1  👑0  🎟️0", 21},
		{"Sorcery next line with rock", "Next: 🌿 Verdant Growth L1 (0/25 🪨)", 35},
	}

	for _, tt := range testsTabby {
		t.Run("Tabby_"+tt.name, func(t *testing.T) {
			got := VisibleLen(tt.input)
			if got != tt.want {
				t.Errorf("VisibleLen(%q) with Tabby profile (2,1,1) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}

	// Mode 4: Windows PowerShell / Windows Terminal (2-cell standard, 2-cell VS-16, 2-cell Extended-A)
	SetEmojiProfile(2, 2, 2)
	testsPowerShell := []struct {
		name  string
		input string
		want  int
	}{
		{"Standard emoji", "📊", 2},
		{"Compass emoji", "🧭", 2},
		{"Coin Extended-A emoji", "🪙", 2},
		{"Rock Extended-A emoji", "🪨", 2},
		{"Crossed swords VS-16", "⚔️", 2},
		{"Pickaxe VS-16", "⛏️", 2},
		{"Ticket VS-16", "🎟️", 2},
		{"Dagger VS-16", "🗡️", 2},
		{"Whirlwind VS-16", "🌪️", 2},
		{"Comet VS-16", "☄️", 2},
		{"Medal VS-16", "🎖️", 2},
		{"Heart VS-16", "❤️", 2},
		{"Resource loot emojis", "⛏️ 🪙 👑 🎟️", 11},
		{"Combat attack line", "[10:14:15] 🗡️ Hero sneeded Bird for 10 dmg (Bird HP: 0/14)", 58},
		{"Foe Slayer achievement", "⚔️ Foe Slayer", 13},
		{"Titan Vigor achievement", "❤️ Titan's Vig", 14},
	}

	for _, tt := range testsPowerShell {
		t.Run("PowerShell_"+tt.name, func(t *testing.T) {
			got := VisibleLen(tt.input)
			if got != tt.want {
				t.Errorf("VisibleLen(%q) with PowerShell profile (2,2,2) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}

	// Reset to detected default
	resetEmojiProbe()
	SetEmojiWidth(DetectDefaultEmojiWidth())
}

func TestEmojiWidthDetectionAndSetting(t *testing.T) {
	prev := EmojiWidth()
	defer SetEmojiWidth(prev)

	SetEmojiWidth(1)
	if EmojiWidth() != 1 {
		t.Errorf("EmojiWidth = %d, want 1", EmojiWidth())
	}

	SetEmojiWidth(2)
	if EmojiWidth() != 2 {
		t.Errorf("EmojiWidth = %d, want 2", EmojiWidth())
	}

	// Test boundary clamping
	SetEmojiWidth(0)
	if EmojiWidth() != 1 {
		t.Errorf("EmojiWidth clamped from 0 = %d, want 1", EmojiWidth())
	}
	SetEmojiWidth(5)
	if EmojiWidth() != 2 {
		t.Errorf("EmojiWidth clamped from 5 = %d, want 2", EmojiWidth())
	}
}

func TestDetectDefaultEmojiWidth(t *testing.T) {
	// 1. Explicit env override 1
	t.Setenv("SNEED_EMOJI_WIDTH", "1")
	if w := DetectDefaultEmojiWidth(); w != 1 {
		t.Errorf("DetectDefaultEmojiWidth with SNEED_EMOJI_WIDTH=1 = %d, want 1", w)
	}

	// 2. Explicit env override 2
	t.Setenv("SNEED_EMOJI_WIDTH", "2")
	if w := DetectDefaultEmojiWidth(); w != 2 {
		t.Errorf("DetectDefaultEmojiWidth with SNEED_EMOJI_WIDTH=2 = %d, want 2", w)
	}

	t.Setenv("SNEED_EMOJI_WIDTH", "")

	// 3. Apple_Terminal
	t.Setenv("TERM_PROGRAM", "Apple_Terminal")
	if w := DetectDefaultEmojiWidth(); w != 2 {
		t.Errorf("DetectDefaultEmojiWidth for Apple_Terminal = %d, want 2", w)
	}

	// 4. Suckless ST
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("TERM", "st-256color")
	if w := DetectDefaultEmojiWidth(); w != 2 {
		t.Errorf("DetectDefaultEmojiWidth for st-256color = %d, want 2", w)
	}

	// 5. Antigravity CFBundleIdentifier
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("__CFBundleIdentifier", "com.google.antigravity")
	if w := DetectDefaultEmojiWidth(); w != 1 {
		t.Errorf("DetectDefaultEmojiWidth for Antigravity CFBundleIdentifier = %d, want 1", w)
	}

	// 6. VSCode CFBundleIdentifier
	t.Setenv("__CFBundleIdentifier", "com.microsoft.VSCode")
	if w := DetectDefaultEmojiWidth(); w != 1 {
		t.Errorf("DetectDefaultEmojiWidth for VSCode CFBundleIdentifier = %d, want 1", w)
	}

	// 7. AGY_* environment variable
	t.Setenv("__CFBundleIdentifier", "")
	t.Setenv("AGY_BROWSER_ACTIVE_PORT_FILE", "/some/path")
	if w := DetectDefaultEmojiWidth(); w != 1 {
		t.Errorf("DetectDefaultEmojiWidth with AGY_* env = %d, want 1", w)
	}

	// 8. ANTIGRAVITY_* environment variable
	t.Setenv("AGY_BROWSER_ACTIVE_PORT_FILE", "")
	t.Setenv("ANTIGRAVITY_APP_DATA_DIR", "/some/path")
	if w := DetectDefaultEmojiWidth(); w != 1 {
		t.Errorf("DetectDefaultEmojiWidth with ANTIGRAVITY_* env = %d, want 1", w)
	}
	t.Setenv("ANTIGRAVITY_APP_DATA_DIR", "")

	// 9. Tabby TERM_PROGRAM
	t.Setenv("TERM_PROGRAM", "Tabby")
	std, vs16, extA := DetectDefaultEmojiProfile()
	if std != 2 || vs16 != 1 || extA != 1 {
		t.Errorf("DetectDefaultEmojiProfile for Tabby = (%d,%d,%d), want (2,1,1)", std, vs16, extA)
	}
	t.Setenv("TERM_PROGRAM", "")

	// 10. Windows Terminal (WT_SESSION) / Windows OS
	t.Setenv("WT_SESSION", "some-guid")
	std, vs16, extA = DetectDefaultEmojiProfile()
	if std != 2 || vs16 != 2 || extA != 2 {
		t.Errorf("DetectDefaultEmojiProfile for WT_SESSION = (%d,%d,%d), want (2,2,2)", std, vs16, extA)
	}
	t.Setenv("WT_SESSION", "")

	// Clear any host IDE env vars before testing pure Windows OS fallback
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 {
			k, v := strings.ToUpper(parts[0]), strings.ToLower(parts[1])
			if strings.HasPrefix(k, "ANTIGRAVITY_") || strings.HasPrefix(k, "AGY_") || strings.HasPrefix(k, "VSCODE_") ||
				strings.Contains(v, "antigravity") {
				t.Setenv(parts[0], "")
			}
		}
	}
	std, vs16, extA = detectEmojiProfileForOS("windows")
	if std != 2 || vs16 != 2 || extA != 2 {
		t.Errorf("detectEmojiProfileForOS(windows) = (%d,%d,%d), want (2,2,2)", std, vs16, extA)
	}
}

func TestConsumeCPRResponses(t *testing.T) {
	defer resetEmojiProbe()

	// Start with standard POSIX profile (2, 1, 2)
	SetEmojiProfile(2, 1, 2)
	beginCPRProbeWindow()

	// 1. Simulate Tabby over SSH to Void Linux replying:
	// Row 1 (📊): col 3 -> width 2
	// Row 2 (⚔️): col 2 -> width 1
	// Row 3 (🪙): col 2 -> width 1
	rem, updated := ConsumeCPRResponses("\x1b[1;3R\x1b[2;2R\x1b[3;2R")
	if rem != "" {
		t.Errorf("Expected empty remaining input after CPR consumption, got %q", rem)
	}
	if !updated {
		t.Errorf("Expected updated=true when ExtA width changes from 2 to 1")
	}
	if EmojiWidth() != 2 || VS16EmojiWidth() != 1 || ExtAEmojiWidth() != 1 {
		t.Errorf("Expected Tabby profile (2,1,1), got (%d,%d,%d)", EmojiWidth(), VS16EmojiWidth(), ExtAEmojiWidth())
	}

	// 2. Simulate split CPR response for Windows PowerShell (2, 2, 2) mixed with user key 'u'
	beginCPRProbeWindow()
	rem1, upd1 := ConsumeCPRResponses("\x1b[1;3R\x1b[2;")
	if rem1 != "" || upd1 {
		t.Errorf("Expected partial sequence buffered with no update yet, got rem=%q upd=%v", rem1, upd1)
	}
	rem2, upd2 := ConsumeCPRResponses("3R\x1b[3;3Ru")
	if rem2 != "u" {
		t.Errorf("Expected remaining user key 'u', got %q", rem2)
	}
	if !upd2 {
		t.Errorf("Expected updated=true after completing PowerShell CPR replies")
	}
	if EmojiWidth() != 2 || VS16EmojiWidth() != 2 || ExtAEmojiWidth() != 2 {
		t.Errorf("Expected PowerShell profile (2,2,2), got (%d,%d,%d)", EmojiWidth(), VS16EmojiWidth(), ExtAEmojiWidth())
	}

	// 3. Normal escape sequences (arrow keys, SGR mouse) must pass through untouched
	mouseIn := "\x1b[<0;15;22M"
	remMouse, updMouse := ConsumeCPRResponses(mouseIn)
	if remMouse != mouseIn || updMouse {
		t.Errorf("Expected mouse sequence preserved untouched, got %q (upd=%v)", remMouse, updMouse)
	}
}

func TestRendererOutput(t *testing.T) {
	var buf bytes.Buffer
	r := NewCustomRenderer(&buf, func() (int, int) {
		return 80, 24
	})

	frame := "Line 1: Status\nLine 2: Ready\n>>"
	r.RenderFrame(frame)

	output := buf.String()
	if !strings.Contains(output, "Line 1: Status") {
		t.Errorf("Expected output to contain 'Line 1: Status', got: %s", output)
	}
	if !strings.Contains(output, "Line 2: Ready") {
		t.Errorf("Expected output to contain 'Line 2: Ready', got: %s", output)
	}
}

func TestRenderFrameFullWidthOmitsClearLine(t *testing.T) {
	var buf bytes.Buffer
	r := NewCustomRenderer(&buf, func() (int, int) {
		return 10, 5
	})
	fullLine := "1234567890"
	shortLine := "12345"
	r.RenderFrame(fullLine + "\n" + shortLine)
	out := buf.String()

	// Full width line (10 chars in 10-col terminal) should NOT have \033[K (prevents erasing rightmost border)
	if strings.Contains(out, "1234567890\033[K") {
		t.Errorf("Full width line should NOT emit \\033[K, got: %q", out)
	}
	// Short line (5 chars in 10-col terminal) SHOULD have \033[K to clear leftover cells
	if !strings.Contains(out, "12345\033[K") {
		t.Errorf("Short line SHOULD emit \\033[K, got: %q", out)
	}
}

func TestDifferentialRendering(t *testing.T) {
	var buf bytes.Buffer
	r := NewCustomRenderer(&buf, func() (int, int) {
		return 80, 24
	})

	// Frame 1
	frame1 := "Line A\nLine B\nLine C\n>>"
	r.RenderFrame(frame1)
	buf.Reset() // Clear buffer to only observe diff output

	// Frame 2: Only Line B changes
	frame2 := "Line A\nLine B MODIFIED\nLine C\n>>"
	r.RenderFrame(frame2)

	diffOutput := buf.String()

	// Line B MODIFIED must be in diff output
	if !strings.Contains(diffOutput, "Line B MODIFIED") {
		t.Errorf("Expected diff output to include changed line 'Line B MODIFIED', got: %s", diffOutput)
	}

	// Line A should NOT be re-rendered (differential skip)
	if strings.Contains(diffOutput, "Line A") {
		t.Errorf("Line A did not change and should not be re-rendered in differential pass")
	}
}

func TestClearScreen(t *testing.T) {
	var buf bytes.Buffer
	r := NewCustomRenderer(&buf, func() (int, int) {
		return 80, 24
	})

	r.ClearScreen()
	expected := "\033[2J\033[H"
	if buf.String() != expected {
		t.Errorf("ClearScreen output = %q, want %q", buf.String(), expected)
	}
}

func TestShrinkingFrameClearsArtifacts(t *testing.T) {
	var buf bytes.Buffer
	r := NewCustomRenderer(&buf, func() (int, int) {
		return 80, 24
	})

	// Frame 1: 5 lines (e.g. menu with multi-line notification)
	frame1 := "Header\nStats\nMenu\nNotification Line 1\nNotification Line 2\n>>"
	r.RenderFrame(frame1)

	buf.Reset()

	// Frame 2: 4 lines (notification expired, shorter menu)
	frame2 := "Header\nStats\nMenu\nHint\n>>"
	r.RenderFrame(frame2)

	diffOutput := buf.String()

	// Row 6 (formerly Notification Line 2) must be cleared with \033[2K
	if !strings.Contains(diffOutput, "\033[6;1H\033[2K") {
		t.Errorf("Expected diff output to clear leftover row 6 with \\033[6;1H\\033[2K, got: %q", diffOutput)
	}

	// Below frame content (row 6), \033[J should be emitted to clear down to bottom of screen
	if !strings.Contains(diffOutput, "\033[6;1H\033[J") {
		t.Errorf("Expected diff output to wipe screen below active frame with \\033[6;1H\\033[J, got: %q", diffOutput)
	}
}

func TestTruncateVisible(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxWidth int
		wantLen  int
	}{
		{"Empty string", "", 10, 0},
		{"Zero width", "Hello", 0, 0},
		{"Negative width", "Hello", -5, 0},
		{"Within width ASCII", "Hello", 10, 5},
		{"Exact width ASCII", "Hello", 5, 5},
		{"Truncated ASCII", "Hello World", 5, 5},
		{"Truncated ANSI colored", "\x1b[31mRed Alert!\x1b[0m", 3, 3},
		{"CJK wide runes", "四川简州猫", 4, 4},
		{"CJK wide runes odd limit", "四川简州猫", 5, 4},
		{"Emoji within limit", "🗡️ Hero", 10, 6},
		{"Emoji truncated", "🗡️ Hero sneeded Bird", 7, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TruncateVisible(tt.input, tt.maxWidth)
			gotLen := VisibleLen(got)
			if gotLen > tt.maxWidth && tt.maxWidth > 0 {
				t.Errorf("TruncateVisible(%q, %d) VisibleLen = %d, exceeds maxWidth %d", tt.input, tt.maxWidth, gotLen, tt.maxWidth)
			}
			if tt.maxWidth > 0 && gotLen != tt.wantLen {
				t.Errorf("TruncateVisible(%q, %d) VisibleLen = %d, want %d", tt.input, tt.maxWidth, gotLen, tt.wantLen)
			}
			if tt.maxWidth <= 0 && got != "" {
				t.Errorf("TruncateVisible(%q, %d) = %q, want empty", tt.input, tt.maxWidth, got)
			}
		})
	}
}

func TestParseMouseClick(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantCol int
		wantRow int
		wantOk  bool
	}{
		{"Valid left press standard", "\x1b[<0;15;22M", 15, 22, true},
		{"Valid left press trailing semi", "\x1b[<0;15;22;M", 15, 22, true},
		{"Valid top-left corner", "\x1b[<0;1;1M", 1, 1, true},
		{"Valid large coordinates", "\x1b[<0;120;45M", 120, 45, true},
		{"Mouse release (lowercase m)", "\x1b[<0;15;22m", 0, 0, false},
		{"Right button press", "\x1b[<2;15;22M", 0, 0, false},
		{"Middle button press", "\x1b[<1;15;22M", 0, 0, false},
		{"Mouse drag / motion", "\x1b[<32;15;22M", 0, 0, false},
		{"Empty string", "", 0, 0, false},
		{"Ordinary character", "a", 0, 0, false},
		{"Arrow key escape", "\x1b[A", 0, 0, false},
		{"Missing suffix M", "\x1b[<0;15;22", 0, 0, false},
		{"Malformed parts count", "\x1b[<0;15;M", 0, 0, false},
		{"Malformed part count excess", "\x1b[<0;15;22;33;M", 0, 0, false},
		{"Non-numeric button", "\x1b[<btn;15;22;M", 0, 0, false},
		{"Non-numeric col", "\x1b[<0;col;22;M", 0, 0, false},
		{"Non-numeric row", "\x1b[<0;15;row;M", 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col, row, ok := ParseMouseClick(tt.input)
			if ok != tt.wantOk {
				t.Fatalf("ParseMouseClick(%q) ok = %v, wantOk = %v", tt.input, ok, tt.wantOk)
			}
			if ok {
				if col != tt.wantCol || row != tt.wantRow {
					t.Errorf("ParseMouseClick(%q) = (%d, %d), want (%d, %d)", tt.input, col, row, tt.wantCol, tt.wantRow)
				}
			}
		})
	}
}

func TestFormatCompactNumber(t *testing.T) {
	cases := []struct {
		input int64
		want  string
	}{
		{0, "0"},
		{5, "5"},
		{250, "250"},
		{999, "999"},
		{1000, "1k"},
		{1050, "1.1k"},
		{1500, "1.5k"},
		{9999, "10k"},
		{10000, "10k"},
		{25500, "25.5k"},
		{50000, "50k"},
		{100000, "100k"},
		{250000, "250k"},
		{999499, "999k"},
		{999999, "1M"},
		{1000000, "1M"},
		{2500000, "2.5M"},
		{10049000, "10M"},
		{50000000, "50M"},
		{1000000000, "1B"},
		{2500000000, "2.5B"},
		{-500, "-500"},
		{-100000, "-100k"},
		{-2500000, "-2.5M"},
	}

	for _, tc := range cases {
		got := FormatCompactNumber(tc.input)
		if got != tc.want {
			t.Errorf("FormatCompactNumber(%d) = %q, want %q", tc.input, got, tc.want)
		}
	}

	// Test Float variant
	if FormatCompactNumberFloat(50000.0) != "50k" {
		t.Errorf("FormatCompactNumberFloat(50000.0) failed: %s", FormatCompactNumberFloat(50000.0))
	}
	if FormatCompactNumberFloat(10049000.0) != "10M" {
		t.Errorf("FormatCompactNumberFloat(10049000.0) failed: %s", FormatCompactNumberFloat(10049000.0))
	}
}


