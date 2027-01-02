package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/lonsty/diffwalk/internal/ui"
)

// stripUsageANSI removes SGR sequences so styled text can be compared with
// the plain rendering.
func stripUsageANSI(s string) string {
	for {
		start := strings.Index(s, "\x1b[")
		if start < 0 {
			return s
		}
		end := strings.IndexByte(s[start:], 'm')
		if end < 0 {
			return s
		}
		s = s[:start] + s[start+end+1:]
	}
}

// TestColorizeUsageStylesAndPreservesText guards the styled help keeps the
// exact plain text (ANSI adds no display width) and applies the documented
// roles: bold title, bold cyan headings/keys/synopsis command, plain
// descriptions.
func TestColorizeUsageStylesAndPreservesText(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	plain := usageDocText(commentSubDoc("list"))
	styled := colorizeUsage(plain)
	if got := stripUsageANSI(styled); got != plain {
		t.Fatalf("colorizeUsage changed the visible text\n got %q\nwant %q", got, plain)
	}
	for _, want := range []string{
		usageBold + "diffwalk comment list — list review comments" + usageReset,
		usageBoldCyan + "USAGE" + usageReset,
		usageBoldCyan + "OPTIONS" + usageReset,
		usageBoldCyan + "NOTES" + usageReset,
		usageBold + "  diffwalk comment list" + usageReset,
		usageBoldCyan + "--json" + usageReset,
		usageBoldCyan + "--sort KEY" + usageReset,
	} {
		if !strings.Contains(styled, want) {
			t.Fatalf("styled help missing %q:\n%q", want, styled[:min(len(styled), 600)])
		}
	}
}

// TestColorizeUsageDefinitionProseNotKey guards prose rows that merely start
// with a capitalised word or a number are not styled as definition keys.
func TestColorizeUsageDefinitionProseNotKey(t *testing.T) {
	plain := "diffwalk x — t\n\nNOTES\n  Write commands (reply) require --as NAME.\n  Read-only subcommands are safe.\n  Without --scope, the range is derived.\n  The filter applies to counts.\n  --json                  print JSON.\n  NO_COLOR            disables colour.\n"
	styled := colorizeUsage(plain)
	if got := stripUsageANSI(styled); got != plain {
		t.Fatalf("visible text changed: %q", got)
	}
	for _, prose := range []string{"  Write commands", "  Read-only subcommands", "  Without --scope", "  The filter applies"} {
		if strings.Contains(styled, usageBoldCyan+strings.TrimPrefix(prose, "  ")) {
			t.Fatalf("prose row %q styled as a definition key:\n%q", prose, styled)
		}
	}
	if !strings.Contains(styled, "  "+usageBoldCyan+"--json"+usageReset+"                  print JSON.") {
		t.Fatalf("flag row not styled:\n%q", styled)
	}
	if !strings.Contains(styled, "  "+usageBoldCyan+"NO_COLOR"+usageReset+"            disables colour.") {
		t.Fatalf("env key row not styled:\n%q", styled)
	}
}

// TestColorizeUsageCommandsAndSynopsis guards COMMANDS rows style the
// subcommand name, and synopsis rows bold only the command words.
func TestColorizeUsageCommandsAndSynopsis(t *testing.T) {
	plain := "diffwalk comment — t\n\nUSAGE\n  diffwalk comment list [options]\n\nCOMMANDS\n  list            list review comments\n  (none)          start the TUI\n"
	styled := colorizeUsage(plain)
	if got := stripUsageANSI(styled); got != plain {
		t.Fatalf("visible text changed: %q", got)
	}
	if !strings.Contains(styled, "  "+usageBoldCyan+"list"+usageReset+"            list review comments") {
		t.Fatalf("COMMANDS row key not styled:\n%q", styled)
	}
	if !strings.Contains(styled, "  "+usageBoldCyan+"(none)"+usageReset+"          start the TUI") {
		t.Fatalf("(none) row key not styled:\n%q", styled)
	}
	if !strings.Contains(styled, usageBold+"  diffwalk comment list"+usageReset+" [options]") {
		t.Fatalf("synopsis command words not bold:\n%q", styled)
	}
}

// TestUsageColorizePlainStaysPlainForNonTerminals guards buffers (tests,
// pipes, files) never get ANSI even when the environment forces colour.
func TestUsageColorizePlainStaysPlainForNonTerminals(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("TERM", "xterm-256color")
	var buf bytes.Buffer
	plain := usageText(commentUsage)
	if got := usageTextFor(&buf, commentUsage); got != plain {
		t.Fatalf("non-terminal writer received styling")
	}
	if got := usageColorizePlain("x\n", &buf); got != "x\n" {
		t.Fatalf("usageColorizePlain styled a buffer: %q", got)
	}
	if got := usageColorizeKeymap("keys:\n", 20, &buf); got != "keys:\n" {
		t.Fatalf("usageColorizeKeymap styled a buffer: %q", got)
	}
	// The help subcommand keeps plain output on buffers too.
	if code, out, errs := runHelp(t, "help"); code != 0 || errs != "" || strings.Contains(out, "\x1b[") {
		t.Fatalf("help help styled a buffer (code=%d errs=%q)", code, errs)
	}
}

// TestColorizeKeymapUsage guards the help keys styling: section titles and
// the key column are bold cyan, notes are dim, and the visible text is
// unchanged.
func TestColorizeKeymapUsage(t *testing.T) {
	plain := ui.KeymapUsageTextAt(90)
	styled := colorizeKeymapUsage(plain, ui.KeymapUsageDescCol())
	if got := stripUsageANSI(styled); got != plain {
		t.Fatalf("colorizeKeymapUsage changed the visible text")
	}
	if !strings.Contains(styled, usageBold+"diffwalk keys — full TUI key reference"+usageReset) {
		t.Fatalf("title line not styled")
	}
	if !strings.Contains(styled, usageBoldCyan+"KEYS"+usageReset) {
		t.Fatalf("KEYS heading not styled")
	}
	if !strings.Contains(styled, usageBoldCyan+"  navigation:"+usageReset) {
		t.Fatalf("section heading not styled")
	}
	if !strings.Contains(styled, "    "+usageBoldCyan+"esc q"+usageReset) {
		t.Fatalf("key column not styled")
	}
	if !strings.Contains(styled, usageDim) {
		t.Fatalf("note rows not dim")
	}
	// Every styled line keeps the same display width as the plain line.
	sp, ss := strings.Split(plain, "\n"), strings.Split(styled, "\n")
	if len(sp) != len(ss) {
		t.Fatalf("line count changed: %d -> %d", len(sp), len(ss))
	}
	for i := range sp {
		if ansi.StringWidth(ss[i]) != ansi.StringWidth(sp[i]) {
			t.Fatalf("line %d width changed: %q", i, ss[i])
		}
	}
}

// TestUsageColorizeWithRegularFileStaysPlain guards the colour gate: an
// *os.File that is not a char device (redirected output) stays plain even
// when colour is forced.
func TestUsageColorizeWithRegularFileStaysPlain(t *testing.T) {
	path := t.TempDir() + "/out.txt"
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("TERM", "xterm-256color")
	if got := usageTextFor(f, commentSubDoc("list").render()); strings.Contains(got, "\x1b[") {
		t.Fatalf("regular file received styling: %q", got)
	}
}

// TestColorizeKeymapUsageMultiByteKeys guards the key column is split by
// display width, not bytes, so multi-byte key glyphs are styled whole.
func TestColorizeKeymapUsageMultiByteKeys(t *testing.T) {
	plain := ui.KeymapUsageTextAt(100)
	styled := colorizeKeymapUsage(plain, ui.KeymapUsageDescCol())
	for _, want := range []string{
		usageBoldCyan + "shift+↓ shift+↑" + usageReset + " expand all / collapse all",
		usageBoldCyan + "⏎ l →" + usageReset,
	} {
		if !strings.Contains(styled, want) {
			t.Fatalf("multi-byte key not styled whole, missing %q", want)
		}
	}
	if got := stripUsageANSI(styled); got != plain {
		t.Fatal("visible text changed")
	}
}

// TestColourGateRespectsDumbTerminal guards TERM=dumb/empty keeps help plain
// even when CLICOLOR_FORCE is set.
func TestColourGateRespectsDumbTerminal(t *testing.T) {
	for _, term := range []string{"dumb", ""} {
		t.Setenv("NO_COLOR", "")
		t.Setenv("CLICOLOR_FORCE", "1")
		t.Setenv("TERM", term)
		f, err := os.CreateTemp(t.TempDir(), "out")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if got := usageTextFor(f, commentSubDoc("list").render()); strings.Contains(got, "\x1b[") {
			t.Fatalf("TERM=%q styled non-terminal", term)
		}
	}
}
