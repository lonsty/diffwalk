package ui

import (
	"testing"
)

func TestQueryTerms(t *testing.T) {
	cases := []struct {
		q    string
		want []string
	}{
		{"", nil},
		{"   \t ", nil},
		{"alpha", []string{"alpha"}},
		{"  Alpha  ", []string{"alpha"}},
		{"a.txt fix", []string{"a.txt", "fix"}},
		{"A B a   b", []string{"a", "b"}},
		{"中文 文件", []string{"中文", "文件"}},
		{"one two three", []string{"one", "two", "three"}},
	}
	for _, c := range cases {
		got := queryTerms(c.q)
		if len(got) != len(c.want) {
			t.Fatalf("queryTerms(%q) = %v, want %v", c.q, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("queryTerms(%q) = %v, want %v", c.q, got, c.want)
			}
		}
	}
}

func TestMatchesQueryTerms(t *testing.T) {
	if !matchesQueryTerms("alpha/file.go", nil) {
		t.Fatal("empty terms must match")
	}
	if !matchesQueryTerms("alpha/file.go", []string{"alpha", "file.go"}) {
		t.Fatal("all terms present must match")
	}
	if matchesQueryTerms("alpha/file.go", []string{"alpha", "beta"}) {
		t.Fatal("missing term must not match")
	}
	if matchesQueryTerms("alpha/file.go", []string{"FILE", "alpha"}) {
		t.Fatal("terms are expected lowercased by queryTerms")
	}
}

func TestQueryMatchSpans(t *testing.T) {
	cases := []struct {
		name  string
		s     string
		q     string
		spans [][2]int
	}{
		{"empty query", "abc", "", nil},
		{"single term equals substring", "Alpha.go", "alpha", substringMatchSpans("Alpha.go", "alpha")},
		{"two terms separate", "alpha/file.go", "alpha file", [][2]int{{0, 5}, {6, 10}}},
		{"two terms out of order", "alpha/file.go", "file alpha", [][2]int{{0, 5}, {6, 10}}},
		{"overlapping merge", "abcdef", "abc cde", [][2]int{{0, 5}}},
		{"adjacent merge", "abcdef", "abc def", [][2]int{{0, 6}}},
		{"one term missing", "alpha/file.go", "alpha zzz", [][2]int{{0, 5}}},
		{"case-insensitive terms", "Alpha/FILE.go", "file ALPHA", [][2]int{{0, 5}, {6, 10}}},
		{"cjk", "中文目录/文件", "文件 中文", [][2]int{{0, 2}, {5, 7}}},
	}
	for _, c := range cases {
		got := queryMatchSpans(c.s, c.q)
		if len(got) != len(c.spans) {
			t.Fatalf("%s: spans=%v want %v", c.name, got, c.spans)
		}
		for i := range got {
			if got[i] != c.spans[i] {
				t.Fatalf("%s: spans=%v want %v", c.name, got, c.spans)
			}
		}
	}
	// No match with any term leaves no emphasis.
	if got := queryMatchSpans("alpha.go", "zzz"); got != nil {
		t.Fatalf("no match spans = %v", got)
	}
}
