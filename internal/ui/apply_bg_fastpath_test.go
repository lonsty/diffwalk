package ui

import (
	"strings"
	"testing"
)

// refApplyBg is the pre-fast-path implementation kept as the behavioural
// reference (plain byte-copy loop over the whole line).
func refApplyBg(line, bg string) string {
	open := sgrBgOpen(bg)
	if open == "" {
		return line
	}
	var b strings.Builder
	b.Grow(len(line) + 16)
	b.WriteString(open)
	for i := 0; i < len(line); {
		if line[i] == '\033' && i+1 < len(line) && line[i+1] == '[' {
			end := i + 2
			for end < len(line) && (line[end] < 0x40 || line[end] > 0x7e) {
				end++
			}
			if end < len(line) {
				final := line[end]
				params := line[i+2 : end]
				switch final {
				case 'm':
					kept, reset := stripBgParams(params)
					if kept != "" {
						b.WriteString("\033[")
						b.WriteString(kept)
						b.WriteString("m")
					} else if reset {
						b.WriteString("\033[0m")
					}
					if reset {
						b.WriteString(open)
					}
					i = end + 1
					continue
				case 'K':
					i = end + 1
					continue
				}
				b.WriteString(line[i : end+1])
				i = end + 1
				continue
			}
		}
		b.WriteByte(line[i])
		i++
	}
	b.WriteString("\033[49m")
	return b.String()
}

func TestApplyBgPlainLineFastPathMatchesReference(t *testing.T) {
	bgs := []string{"235", "236", "#161b22", "", "not-a-colour"}
	lines := []string{
		"", "hello", "  indented\twith tab  ", strings.Repeat("x", 300),
		"中文 🚀 alpha e\u0301", "a\x1bXb", // ESC but not CSI: slow path
	}
	for _, bg := range bgs {
		for _, line := range lines {
			if got, want := applyBg(line, bg), refApplyBg(line, bg); got != want {
				t.Fatalf("applyBg(%q,%q):\ngot  %q\nwant %q", line, bg, got, want)
			}
		}
	}
	// Every no-ESC line and valid background takes the fast path and returns
	// exactly open + line + reset.
	for _, bg := range bgs {
		open := sgrBgOpen(bg)
		for _, line := range lines {
			if strings.IndexByte(line, '\033') >= 0 {
				continue
			}
			want := line
			if open != "" {
				want = open + line + "\033[49m"
			}
			if got := applyBg(line, bg); got != want {
				t.Fatalf("applyBg(%q,%q) = %q want %q", line, bg, got, want)
			}
		}
	}
	// Plain ASCII line (the hot case) and a very long plain line.
	long := strings.Repeat("abcdefgh", 4096)
	for _, line := range []string{"plain", long} {
		if got, want := applyBg(line, "235"), sgrBgOpen("235")+line+"\033[49m"; got != want {
			t.Fatalf("plain fast path mismatch len=%d", len(line))
		}
	}
}

func TestApplyBgStyledLinesStillMatchReference(t *testing.T) {
	lines := []string{
		"\x1b[38;5;28m+ added\x1b[0m",
		"\x1b[31mred\x1b[39m",
		"\x1b[48;5;22m\x1b[0m\x1b[0K",
		"\x1b[1;48;2;0;40;0;38;2;1;2;3mtext\x1b[0m",
		"\x1b[2Jclear\x1b[?25l",
	}
	for _, bg := range []string{"235", "#161b22"} {
		for _, line := range lines {
			if got, want := applyBg(line, bg), refApplyBg(line, bg); got != want {
				t.Fatalf("applyBg(%q,%q):\ngot  %q\nwant %q", line, bg, got, want)
			}
		}
	}
}

func BenchmarkApplyBgPlain(b *testing.B) {
	line := "  return strings.TrimSpace(v) // no escapes here"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = applyBg(line, "235")
	}
}

func BenchmarkRefApplyBgPlain(b *testing.B) {
	line := "  return strings.TrimSpace(v) // no escapes here"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refApplyBg(line, "235")
	}
}

func TestApplyBgEveryByteClassMatchesReference(t *testing.T) {
	// A line covering every non-ESC byte value 0x00..0xff except 0x1b; the
	// fast path must byte-copy it exactly like the old slow loop.
	line := make([]byte, 0, 255)
	for c := 0; c < 256; c++ {
		if c == 0x1b {
			continue
		}
		line = append(line, byte(c))
	}
	s := string(line)
	if got, want := applyBg(s, "235"), refApplyBg(s, "235"); got != want {
		t.Fatalf("all-byte-class line mismatch:\ngot  %q\nwant %q", got, want)
	}
}
