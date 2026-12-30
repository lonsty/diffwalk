package ui

import (
	"os"
	"strings"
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
	// Pin DIFFWALK_HOME to a temporary directory so tests never touch the
	// user's real global diffwalk database.
	dir, err := os.MkdirTemp("", "diffwalk-test-home-*")
	if err != nil {
		panic(err)
	}
	os.Setenv("DIFFWALK_HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestColorHelpersSupportTrueColorHex(t *testing.T) {
	if got := sgrBgOpen("236"); got != "\033[48;5;236m" {
		t.Fatalf("256-colour sgrBgOpen = %q", got)
	}
	if got := sgrBgOpen("#161b22"); got != "\033[48;2;22;27;34m" {
		t.Fatalf("hex sgrBgOpen = %q", got)
	}
	if got := sgrBgOpen("bogus"); got != "" {
		t.Fatalf("invalid sgrBgOpen = %q, want empty", got)
	}
	if got := sgrBgOpen("#zzzzzz"); got != "" {
		t.Fatalf("invalid hex sgrBgOpen = %q, want empty", got)
	}
	if got := bgc("#f6f8fa", "x"); got != "\033[48;2;246;248;250mx\033[49m" {
		t.Fatalf("bgc hex = %q", got)
	}
	if got := fg("#79c0ff", "x"); got != "\033[38;2;121;192;255mx\033[39m" {
		t.Fatalf("fg hex = %q", got)
	}
	if got := fg("252", "x"); got != "\033[38;5;252mx\033[39m" {
		t.Fatalf("fg 256 = %q", got)
	}
	// applyBg must honor a hex highlight colour and re-assert it after resets.
	line := "\033[38;5;252mhi\033[0m!"
	got := applyBg(line, "#161b22")
	want := "\033[48;2;22;27;34m\033[38;5;252mhi\033[0m\033[48;2;22;27;34m!\033[49m"
	if got != want {
		t.Fatalf("applyBg hex = %q, want %q", got, want)
	}
	// An invalid background leaves the row unchanged.
	if got := applyBg(line, "bogus"); got != line {
		t.Fatalf("applyBg invalid changed line: %q", got)
	}
}

func TestCommentBackgroundsUseGitHubThemeColours(t *testing.T) {
	if got := themes["dark"].CommentBg; got != "#161b22" {
		t.Fatalf("dark CommentBg = %q, want #161b22", got)
	}
	if got := themes["dark"].CommentHoverBg; got != "#21262d" {
		t.Fatalf("dark CommentHoverBg = %q, want #21262d", got)
	}
	if got := themes["light"].CommentBg; got != "#f6f8fa" {
		t.Fatalf("light CommentBg = %q, want #f6f8fa", got)
	}
	if got := themes["light"].CommentHoverBg; got != "#eaeef2" {
		t.Fatalf("light CommentHoverBg = %q, want #eaeef2", got)
	}
	// Comment borders follow delta 0.24's bright box decoration colour so a
	// comment card stands out among the diff rows.
	if got := themes["dark"].CommentBorder; got != "#388bfd" {
		t.Fatalf("dark CommentBorder = %q, want #388bfd", got)
	}
	if got := themes["light"].CommentBorder; got != "#0550ae" {
		t.Fatalf("light CommentBorder = %q, want #0550ae", got)
	}
	for name, th := range themes {
		if th.CommentFg == "" || th.CommentCursorBg == "" || th.CommentCursorFg == "" {
			t.Errorf("%s: comment fg/cursor colours must be set", name)
		}
		if th.CommentHoverBg == th.CommentBg {
			t.Errorf("%s: hover comment background must differ from CommentBg", name)
		}
	}
}

func TestOptionsFromEnvNoColor(t *testing.T) {
	orig := terminalIsDark
	defer func() { terminalIsDark = orig }()
	terminalIsDark = func() bool { return true }

	t.Setenv("NO_COLOR", "1")
	t.Setenv("DIFFWALK_THEME", "dark")
	opts := OptionsFromEnv()
	if !opts.NoColor {
		t.Fatal("NO_COLOR should set Options.NoColor")
	}
	if opts.Theme.Name != "mono" {
		t.Fatalf("NO_COLOR theme = %q, want mono", opts.Theme.Name)
	}
	if opts.Theme.Accent != "" || opts.Theme.Body != "" || opts.Theme.Added != "" {
		t.Fatalf("mono theme should have empty colours: %+v", opts.Theme)
	}
	if fg(opts.Theme.Accent, "x") != "x" || bgc(opts.Theme.SelBg, "x") != "x" {
		t.Fatal("mono theme fg/bgc should emit plain text")
	}

	// Any non-empty NO_COLOR value disables colour per the NO_COLOR convention
	// (even whitespace, as long as the variable is non-empty).
	t.Setenv("NO_COLOR", "  ")
	opts = OptionsFromEnv()
	if !opts.NoColor || opts.Theme.Name != "mono" {
		t.Fatalf("non-empty NO_COLOR should stay in mono mode: nocolor=%v theme=%q", opts.NoColor, opts.Theme.Name)
	}

	// Unset: normal theme behaviour.
	t.Setenv("NO_COLOR", "")
	t.Setenv("DIFFWALK_THEME", "light")
	opts = OptionsFromEnv()
	if opts.NoColor || opts.Theme.Name != "light" {
		t.Fatalf("no NO_COLOR should use DIFFWALK_THEME: nocolor=%v theme=%q", opts.NoColor, opts.Theme.Name)
	}
}

func TestRenderWithDeltaNoColorStripsANSI(t *testing.T) {
	raw := "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-old\n+new\n"
	colored := renderWithDelta(raw, 80, "dark", false, layoutAuto)
	mono := renderWithDelta(raw, 80, "mono", true, layoutAuto)
	if strings.Contains(mono, "\x1b[") {
		t.Fatalf("NO_COLOR render still contains ANSI: %q", mono)
	}
	// Stripped output stays compatible with the diff line metadata parser when
	// delta is installed (line numbers preserved); without delta it's the raw
	// diff, which parseDiffMeta also understands.
	plain := plainTexts(strings.Split(mono, "\n"))
	meta := parseDiffMeta(plain, 80)
	if len(meta) == 0 {
		t.Fatal("parseDiffMeta found no lines after NO_COLOR strip")
	}
	_ = colored
}

// TestHighlightLineNoColorEmitsNoSGR guards that NO_COLOR search highlighting
// emits no background SGR (previously a malformed "\033[48;5;m") while search
// navigation still finds the match.
func TestHighlightLineNoColorEmitsNoSGR(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.opts.NoColor = true
	m.opts.Theme = monoTheme
	m.theme = monoTheme
	m.searchQuery = "three"
	m.refreshSearch(true)
	if len(m.searchHits) == 0 {
		t.Fatal("setup: search should find a match")
	}
	for _, idx := range m.searchHits {
		out := m.highlightLine(m.diffLines[idx], idx)
		if strings.Contains(out, "\x1b[") {
			t.Fatalf("mono highlight emitted ANSI: %q", out)
		}
	}
	// A colored theme still paints the match.
	m.theme = themes["dark"]
	out := m.highlightLine(m.diffLines[m.searchHits[0]], m.searchHits[0])
	if !strings.Contains(out, "\x1b[48;5;"+m.theme.SearchCurrent+"m") {
		t.Fatalf("dark theme highlight missing background: %q", out)
	}
}
