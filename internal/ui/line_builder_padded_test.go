package ui

import (
	"strings"
	"testing"
)

func TestStringPaddedMatchesLegacyPadding(t *testing.T) {
	builders := []struct {
		name string
		add  func(l *lineBuilder)
	}{
		{"empty", func(l *lineBuilder) {}},
		{"ascii", func(l *lineBuilder) { l.add("hello") }},
		{"styled", func(l *lineBuilder) { l.addColored("51", "hello") }},
		{"wide", func(l *lineBuilder) { l.addColored("51", "中文 ok") }},
		{"icon", func(l *lineBuilder) { l.add("\uf00d file.go") }},
		{"longer-than-width", func(l *lineBuilder) { l.add(strings.Repeat("x", 50)) }},
		{"trailing-space", func(l *lineBuilder) { l.add("abc ") }},
	}
	for _, tc := range builders {
		for _, width := range []int{0, 1, 5, 10, 20, 80} {
			var b lineBuilder
			tc.add(&b)
			legacy := b.String()
			if pad := width - b.Width(); pad > 0 {
				legacy += strings.Repeat(" ", pad)
			}
			var c lineBuilder
			tc.add(&c)
			got := c.StringPadded(width)
			if got != legacy {
				t.Fatalf("%s width %d: StringPadded = %q, want %q", tc.name, width, got, legacy)
			}
		}
	}
}
