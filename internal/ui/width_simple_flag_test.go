package ui

import (
	"strings"
	"testing"
)

// refWidthSimple is the old two-pass reference: widthOf plus a per-rune
// unsafe-width check over the whole string (escape state ignored).
func refWidthSimple(s string) (int, bool) {
	simple := true
	for _, r := range s {
		if r == 0x1b || (r >= 0x20 && r < 0x7f) {
			continue
		}
		if !simpleWidthRune(r) {
			simple = false
			break
		}
	}
	return refWidthOf(s), simple
}

func TestWidthOfSimpleMatchesTwoPassReference(t *testing.T) {
	inputs := []string{
		"", "plain ascii", "+57 -11", "file_000042.go",
		"\033[38;5;75mcoloured\033[39m", "\033[1mbold\033[22m",
		"a\x01b", "ok\x7fok", "\033[0K", "\033", "\x1b[31中mabc",
		"│  ", "├─ ", "✓", "中文", "\uf00d file.go", "e\u0301", "👍",
		"👍🏽", "\U0001F1E6\U0001F1E8", "\x00\x01\x1f",
		"\x1b中abc", "\xff", "a\xffb", "\xe4\xb8", "\xc3\xa9",
		"line \x1b[38;5;75m蓝色\x1b[39m tail", "\x1b]0;t\007x",
		strings.Repeat("x", 16) + "中" + strings.Repeat("y", 9),
		"abcdefgh\x7fabcdefgh", "\033[2m\033[22m",
	}
	for _, in := range inputs {
		gotW, gotSimple := widthOfSimple(in)
		wantW, wantSimple := refWidthSimple(in)
		if gotW != wantW || gotSimple != wantSimple {
			t.Fatalf("widthOfSimple(%q) = (%d,%v), want (%d,%v)", in, gotW, gotSimple, wantW, wantSimple)
		}
		if gotW != widthOf(in) {
			t.Fatalf("widthOf(%q) = %d, widthOfSimple = %d", in, widthOf(in), gotW)
		}
	}
}

func TestLineBuilderNeedsVWMatchesReference(t *testing.T) {
	for _, in := range []string{
		"pkg/sub/file.go", "\uf00d file.go", "中文", "e\u0301", "👍🏽",
		"\x1b]0;t\007x", "a\x01b", "ok\x7fok", "", "✓ · ◆ 2/3 · low",
	} {
		wantW, simple := refWidthSimple(in)
		refNeeds := !simple
		wantDisplay := wantW
		if refNeeds {
			wantDisplay = vw(fg("51", in))
			if in == "" || strings.HasPrefix(in, "\x1b") {
				// addColored wraps in SGR; vw of the wrapped text is the same
				// display width as the plain text with escapes stripped.
				wantDisplay = vw(in)
			}
		}
		for _, path := range []string{"add", "addColored"} {
			var l lineBuilder
			if path == "add" {
				l.add(in)
			} else {
				l.addColored("51", in)
			}
			if l.needsVW != refNeeds {
				t.Fatalf("%s needsVW(%q) = %v, want %v", path, in, l.needsVW, refNeeds)
			}
			if l.Width() != wantW {
				t.Fatalf("%s Width(%q) = %d, want %d", path, in, l.Width(), wantW)
			}
			if got := l.displayWidth(); got != wantDisplay && path == "add" {
				t.Fatalf("add displayWidth(%q) = %d, want %d", in, got, wantDisplay)
			}
		}
	}
}
