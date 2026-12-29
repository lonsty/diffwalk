package ui

import (
	"strings"
	"testing"
)

// refWidthOfASCIIByte is the previous byte-at-a-time ASCII fast path.
func refWidthOfASCIIByte(s string) (int, bool) {
	const (
		stText = iota
		stEsc
		stCSI
	)
	n := 0
	state := stText
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b >= 0x80 {
			return 0, false
		}
		switch state {
		case stEsc:
			state = stCSI
			continue
		case stCSI:
			if b >= 0x40 && b <= 0x7e {
				state = stText
			}
			continue
		}
		switch {
		case b == 0x1b:
			state = stEsc
		case b < 0x20:
		case b < 0x7f:
			n++
		default:
			return 0, false
		}
	}
	return n, true
}

func TestWidthOfASCIIChunkMatchesBytewise(t *testing.T) {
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
		gotN, gotOK := widthOfASCII(in)
		wantN, wantOK := refWidthOfASCIIByte(in)
		if gotN != wantN || gotOK != wantOK {
			t.Fatalf("widthOfASCII(%q) = (%d,%v), want (%d,%v)", in, gotN, gotOK, wantN, wantOK)
		}
	}
	// Long ASCII path exercises many chunks and stays equal to the full width.
	path := strings.Repeat("pkg/sub/file_name_00042.go/", 10)
	if n, ok := widthOfASCII(path); !ok || n != len(path) {
		t.Fatalf("long path: (%d,%v), want (%d,true)", n, ok, len(path))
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
