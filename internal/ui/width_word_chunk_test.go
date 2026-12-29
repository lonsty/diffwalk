package ui

import (
	"strings"
	"testing"
)

func TestWidthOfSinglePassMatchesReference(t *testing.T) {
	inputs := []string{
		"", "a", "abcdefg", "abcdefgh", "abcdefghi",
		strings.Repeat("x", 15), strings.Repeat("x", 16), strings.Repeat("x", 17),
		"abcdefg\x1b[31mred\x1b[39m" + strings.Repeat("y", 20),
		strings.Repeat("xy", 4) + "\x7f" + "abcdefgh",
		strings.Repeat("xy", 4) + "\x01" + strings.Repeat("z", 9),
		strings.Repeat("xy", 4) + "中" + strings.Repeat("z", 9),
		"\x1b[38;5;75m" + strings.Repeat("p", 24) + "\x1b[39m",
		strings.Repeat(" ", 20), strings.Repeat("~", 12),
		// Plain runs of exactly 8 bytes at the end / around escapes.
		"abcdefgh", "xabcdefgh", "\x1b[31mabcdefgh", "abcdefgh\x1b[39m",
		"abcdefgh\x1b[31mabcdefgh", "abcdefghijklmnop",
		"ab\x1b[31mcdefgh", "abcdefg\x1b[31mhijklmnop",
		"abcdefgh\x7f", "abcdefgh\x80", "abcdefg\x1b",
	}
	for _, in := range inputs {
		if got, want := widthOf(in), refWidthOf(in); got != want {
			t.Fatalf("widthOf(%q) = %d, want %d", in, got, want)
		}
	}
	// Long ASCII path exercises many chunks and stays equal to the full width.
	path := strings.Repeat("pkg/sub/file_name_00042.go/", 10)
	if n := widthOf(path); n != len(path) {
		t.Fatalf("long path: %d, want %d", n, len(path))
	}
}

func TestPlainASCII8(t *testing.T) {
	if !plainASCII8("abcdefgh") || !plainASCII8(" ~!@#$%^") {
		t.Fatal("plain printable 8-byte chunk should be accepted")
	}
	bad := []string{
		"abc", "abcdefg", "abcdefg\x1b", "\x1babcdefg", "abcdefg\x1f",
		"abcdefg\x7f", "abcdefg\x80", "abcdefg中",
	}
	for _, in := range bad {
		if plainASCII8(in) {
			t.Fatalf("plainASCII8(%q) = true, want false", in)
		}
	}
}

// TestWidthOfSinglePassSpecialInputs guards the single-pass scanner against
// the old rune loop on tricky bytes: ESC followed by a multi-byte rune, CSI
// interrupted by a high byte, invalid UTF-8, and control bytes.
func TestWidthOfSinglePassSpecialInputs(t *testing.T) {
	inputs := []string{
		"\x1b中abc", "\x1b[31中mabc", "\x1b[31m中文\x1b[39m",
		"\xff", "a\xffb", "\xe4\xb8", "\xc3\xa9", "cafe\u0301",
		"\x00\x01\x1f", "ok\x7fok", "\x1b[1;2;3;4H x",
		"line \x1b[38;5;75m蓝色\x1b[39m tail",
	}
	for _, in := range inputs {
		if got, want := widthOf(in), refWidthOf(in); got != want {
			t.Fatalf("widthOf(%q) = %d, want %d", in, got, want)
		}
	}
}
