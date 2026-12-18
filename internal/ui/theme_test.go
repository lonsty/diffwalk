package ui

import (
	"os"
	"testing"
)

func TestThemeForValueAutoDetectsBackground(t *testing.T) {
	orig := terminalIsDark
	defer func() { terminalIsDark = orig }()

	calls := 0
	terminalIsDark = func() bool { calls++; return false }
	if got := themeForValue(""); got.Name != "light" {
		t.Fatalf("empty (auto) with light terminal = %q, want light", got.Name)
	}
	if got := themeForValue("auto"); got.Name != "light" {
		t.Fatalf("auto with light terminal = %q, want light", got.Name)
	}
	if calls == 0 {
		t.Fatal("auto should probe the terminal background")
	}

	terminalIsDark = func() bool { return true }
	if got := themeForValue("auto"); got.Name != "dark" {
		t.Fatalf("auto with dark terminal = %q, want dark", got.Name)
	}
	if got := themeForValue("AUTO"); got.Name != "dark" {
		t.Fatalf("AUTO (case-insensitive) with dark terminal = %q, want dark", got.Name)
	}

	// Explicit values must not probe the terminal.
	calls = 0
	for _, c := range []struct{ val, want string }{
		{"dark", "dark"},
		{"light", "light"},
		{"LIGHT", "light"},
		{"dark", "dark"},
	} {
		if got := themeForValue(c.val); got.Name != c.want {
			t.Fatalf("themeForValue(%q) = %q, want %q", c.val, got.Name, c.want)
		}
	}
	if calls != 0 {
		t.Fatalf("explicit dark/light should not probe the terminal (calls=%d)", calls)
	}

	// Unknown values fall back to dark.
	if got := themeForValue("solarized"); got.Name != "dark" {
		t.Fatalf("unknown theme = %q, want dark", got.Name)
	}
}

func TestOptionsFromEnvThemeAuto(t *testing.T) {
	orig := terminalIsDark
	defer func() { terminalIsDark = orig }()
	t.Setenv("DIFFWALK_THEME", "")
	terminalIsDark = func() bool { return false }
	if got := OptionsFromEnv().Theme.Name; got != "light" {
		t.Fatalf("default DIFFWALK_THEME on light terminal = %q, want light", got)
	}
	t.Setenv("DIFFWALK_THEME", "light")
	terminalIsDark = func() bool { return true }
	if got := OptionsFromEnv().Theme.Name; got != "light" {
		t.Fatalf("explicit DIFFWALK_THEME=light = %q, want light", got)
	}
	t.Setenv("DIFFWALK_THEME", "dark")
	if got := OptionsFromEnv().Theme.Name; got != "dark" {
		t.Fatalf("explicit DIFFWALK_THEME=dark = %q, want dark", got)
	}
}

// TestMain pins the terminal background probe to dark so tests that rely on
// the old default dark theme (OptionsFromEnv with DIFFWALK_THEME unset) are
// independent of the host terminal's real background. Tests that exercise the
// probe override terminalIsDark themselves and restore it.
func TestMain(m *testing.M) {
	terminalIsDark = func() bool { return true }
	os.Exit(m.Run())
}
