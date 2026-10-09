package renderer

import (
	"bytes"
	"strings"
	"testing"
)

func TestVisibleLen(t *testing.T) {
	tests := []struct {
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := VisibleLen(tt.input)
			if got != tt.want {
				t.Errorf("VisibleLen(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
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
