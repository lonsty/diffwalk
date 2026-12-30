package ui

import (
	"strings"
	"testing"
)

func refFillClip(s string, width int) string {
	return fill(clip(s, width), width)
}

func TestFillClipMatchesReference(t *testing.T) {
	inputs := []string{
		"", "a", "abcde", strings.Repeat("x", 50),
		"中文", "中文中文中文", "🚀 rocket", "e\u0301 combining", "a\x1b[31mred\x1b[39m",
		"│  分支", "mixed 中文 and text that is long enough to clip",
	}
	for _, s := range inputs {
		for w := 0; w <= 80; w++ {
			if got, want := fillClip(s, w), refFillClip(s, w); got != want {
				t.Fatalf("fillClip(%q,%d):\ngot  %q\nwant %q", s, w, got, want)
			}
		}
	}
	// Truncation boundary: width where emoji/grapheme lands exactly at the edge.
	for _, s := range []string{"abcdefgh🚀", "中文🚀abc", "0123456789"} {
		for w := 1; w <= vw(s)+2; w++ {
			if got, want := fillClip(s, w), refFillClip(s, w); got != want {
				t.Fatalf("boundary fillClip(%q,%d):\ngot  %q\nwant %q", s, w, got, want)
			}
		}
	}
}

func BenchmarkFillClip(b *testing.B) {
	s := "\x1b[38;5;252mfeature/very-long-branch-name-for-testing\x1b[39m"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = fillClip(s, 30)
	}
}

func BenchmarkRefFillClip(b *testing.B) {
	s := "\x1b[38;5;252mfeature/very-long-branch-name-for-testing\x1b[39m"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refFillClip(s, 30)
	}
}

// TestViewPickerRightHeaderKeepsOverflow guards that the right column header
// keeps the pre-fillClip semantics: fill(rc, rightW) pads but never truncates
// an over-wide header (e.g. a long branch name at a narrow terminal), unlike
// fill(clip(rc, rightW), rightW).
func TestViewPickerRightHeaderKeepsOverflow(t *testing.T) {
	m := openPickerModel(t)
	m.width, m.height = 30, 12
	m.picker.branch = "feature/branch-long"
	_, rightW := m.pickerColumns()
	rc := m.pickerRightHeader(rightW)
	if vw(rc) <= rightW {
		t.Fatalf("test setup: right header should overflow rightW=%d: %q (vw=%d)", rightW, rc, vw(rc))
	}
	if strings.Contains(rc, "…") {
		t.Fatalf("pickerRightHeader must not clip: %q", rc)
	}
	// fillClip would truncate the over-wide header to "  comm…"; the view
	// must keep fill's pad-only behavior, leaving the tail for scaffold trim.
	if got := fillClip(rc, rightW); !strings.Contains(got, "…") {
		t.Fatalf("test setup: fillClip should clip the over-wide header: %q", got)
	}
	for _, ln := range strings.Split(stripANSI(m.viewPicker()), "\n") {
		i := strings.Index(ln, "│")
		if i < 0 {
			continue
		}
		right := ln[i+len("│"):]
		if strings.Contains(ln, "branches") {
			if strings.Contains(right, "…") || !strings.HasPrefix(right, "  ") {
				t.Fatalf("picker header must keep fill(rc,rightW) semantics, got %q", ln)
			}
			if right == stripANSI(fillClip(rc, rightW)) {
				t.Fatalf("picker header was clipped by fillClip: %q", ln)
			}
			return
		}
	}
	t.Fatalf("picker header row not found:\n%s", stripANSI(m.viewPicker()))
}
