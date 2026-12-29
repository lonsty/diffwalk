package ui

import (
	"strings"
	"testing"
)

// refWidthOf is the previous rune-scanning widthOf implementation, kept as
// the reference for the ASCII byte fast path.
func refWidthOf(s string) int {
	n := 0
	const (
		stText = iota
		stEsc
		stCSI
	)
	state := stText
	for _, r := range s {
		switch state {
		case stEsc:
			state = stCSI
			continue
		case stCSI:
			if r >= 0x40 && r <= 0x7e {
				state = stText
			}
			continue
		}
		switch {
		case r == 0x1b:
			state = stEsc
		case r < 0x20:
		case r < 0x7f:
			n++
		case r >= 0xE000 && r <= 0xF8FF:
			n++
		case isZeroWidth(r):
		case isWide(r):
			n += 2
		default:
			n++
		}
	}
	return n
}

func TestWidthOfMatchesRuneReference(t *testing.T) {
	inputs := []string{
		"", "plain ascii", "a b c", "├─ ", "│  ", "✓", "中文两列", "mixed 中文",
		"\033[38;5;75mcoloured\033[39m", "a\033[1;38;2;1;2;3mb\033[0m c",
		"\033[38;5;237m│  \033[39m\033[38;5;252mfile.go\033[39m",
		"\uf00d file.go", "e\u0301", "👍", "👍🏽", "\U0001F1E6\U0001F1E8",
		"a\x7fb", "a\x01b", "\033[0K", "\033]0;title\007x",
		"x\033[Ay", "\033", "tail\033", "\033\033[31mz\033[39m",
		strings.Repeat("abc ", 50), strings.Repeat("中", 10),
		"\033[38;5;114m+57\033[39m \033[38;5;203m-11\033[39m",
		"pkg/sub/file_000000.go", " 3/5", "✓ · ◆ 2/3 · low · +57 -11",
	}
	for _, in := range inputs {
		if got, want := widthOf(in), refWidthOf(in); got != want {
			t.Fatalf("widthOf(%q) = %d, want %d", in, got, want)
		}
	}
	// Random-ish ASCII mixes with escapes stay equal.
	for _, c := range []string{"\033[1m", "\033[38;5;9m", "\033[39m", "汉字", "😀"} {
		s := "a" + c + "b" + c + "c"
		if got, want := widthOf(s), refWidthOf(s); got != want {
			t.Fatalf("widthOf(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestWidthOfASCIITakesFastPath(t *testing.T) {
	fast := []string{
		"", "plain ascii", "a b c", "+57 -11", "file_000042.go",
		"\033[38;5;75mcoloured\033[39m", "\033[1m\033[22m x \033[2m\033[22m",
		"\033[38;2;1;2;3mrgb\033[39m", "a\x01b", "\033[0K", "\033",
	}
	for _, in := range fast {
		n, ok := widthOfASCII(in)
		if !ok {
			t.Fatalf("widthOfASCII(%q) ok=false, want true (pure ASCII)", in)
		}
		if n != refWidthOf(in) || n != widthOf(in) {
			t.Fatalf("widthOfASCII(%q) = %d, ref=%d widthOf=%d", in, n, refWidthOf(in), widthOf(in))
		}
	}
	slow := []string{
		"│  ", "├─ ", "✓", "中文", "\uf00d file.go", "e\u0301", "👍", "a\x7fb",
	}
	for _, in := range slow {
		if _, ok := widthOfASCII(in); ok {
			t.Fatalf("widthOfASCII(%q) ok=true, want false (must fall back)", in)
		}
		if got, want := widthOf(in), refWidthOf(in); got != want {
			t.Fatalf("widthOf(%q) = %d, want %d", in, got, want)
		}
	}
}

func BenchmarkWidthOfASCII(b *testing.B) {
	s := "\033[38;5;237mfile_000042.go\033[39m"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if widthOf(s) == 0 {
			b.Fatal("zero width")
		}
	}
}

func BenchmarkWidthOfFallback(b *testing.B) {
	s := "\033[38;5;237m├─ \033[39m\033[38;5;252mpkg/sub/file_000042.go\033[39m"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if widthOf(s) == 0 {
			b.Fatal("zero width")
		}
	}
}
