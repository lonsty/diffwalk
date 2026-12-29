package ui

import (
	"testing"
)

func TestIconCacheMatchesIconFor(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.opts.Icons = true
	m.rebuild()
	for _, f := range m.files {
		if got, want := m.iconForFile(f.Path), iconFor(f.Path, true); got != want {
			t.Fatalf("%s: iconForFile=%q want %q", f.Path, got, want)
		}
	}
	// Icons off returns the blank placeholder regardless of the cache.
	m.opts.Icons = false
	for _, f := range m.files {
		if got := m.iconForFile(f.Path); got != " " {
			t.Fatalf("%s: icons off = %q, want blank", f.Path, got)
		}
	}
	// A model without a cache (directly constructed) still resolves icons.
	direct := model{opts: Options{Icons: true}}
	if got, want := direct.iconForFile("README.md"), iconFor("README.md", true); got != want {
		t.Fatalf("fallback = %q want %q", got, want)
	}
}

func TestIconCacheRefreshesOnRebuild(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.opts.Icons = true
	m.rebuild()
	if len(m.files) == 0 {
		t.Fatal("fixture has no files")
	}
	// New content with a new file path: rebuild must add its icon.
	m.files = append(m.files, m.files[0])
	m.files[len(m.files)-1].Path = "brandnew.md"
	m.rebuild()
	if got, want := m.iconForFile("brandnew.md"), iconFor("brandnew.md", true); got != want {
		t.Fatalf("new path icon = %q want %q", got, want)
	}
	if len(m.iconCache) != len(m.files) {
		t.Fatalf("cache len=%d want %d", len(m.iconCache), len(m.files))
	}
}
