package diff

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultRulesMatchPreviousDefaults(t *testing.T) {
	rules := DefaultIgnoreRules()
	low := []string{
		"go.sum", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "uv.lock", "Cargo.lock",
		"deep/dir/foo.sum", "a/b/c_test.go", "proto/x.pb.go", "lib/y.gen.go",
		"static/app.min.js", "static/app.min.css",
	}
	for _, p := range low {
		if !rules.Match(p) {
			t.Errorf("Match(%q) = false, want true under defaults", p)
		}
	}
	normal := []string{"main.go", "README.md", "internal/logic/x.go", "testdata/a.json"}
	for _, p := range normal {
		if rules.Match(p) {
			t.Errorf("Match(%q) = true, want false under defaults", p)
		}
	}
}

func TestIgnoreRuleSyntax(t *testing.T) {
	rules := ParseIgnoreRules(`
# comment
*.md
!README.md
vendor/
/generated.go
pkg/**/gen.go
deep/dir/*.txt
`)
	cases := []struct {
		path string
		want bool
	}{
		{"docs/guide.md", true},
		{"README.md", false},        // negated
		{"docs/README.md", false},   // without a slash the negation matches the name at any depth
		{"vendor/x.go", true},       // directory rule
		{"a/vendor/y.go", true},     // directory rule at any depth
		{"pkg/generated.go", false}, // anchored root pattern does not match nested
		{"generated.go", true},      // anchored root
		{"pkg/a/b/gen.go", true},    // ** spans segments
		{"pkg/gen.go", true},        // ** can match zero segments
		{"deep/dir/a.txt", true},
		{"deep/dir/sub/a.txt", false}, // single-segment * does not cross directories
		{"main.go", false},
	}
	for _, c := range cases {
		if got := rules.Match(c.path); got != c.want {
			t.Errorf("Match(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestIgnoreLaterRuleOverrides(t *testing.T) {
	rules := ParseIgnoreRules("*.go\n!keep.go\nkeep.go\n")
	if !rules.Match("keep.go") {
		t.Fatal("last matching rule must win: the final keep.go rule re-ignores it")
	}
	if !rules.Match("drop.go") {
		t.Fatal("drop.go should match *.go")
	}
	rules = ParseIgnoreRules("*.go\n!keep.go\n")
	if rules.Match("keep.go") {
		t.Fatal("negation should re-include keep.go")
	}
}

func TestLoadIgnoreRulesReplacesDefaults(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "ignore")
	if err := os.WriteFile(p, []byte("*.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rules, err := LoadIgnoreRules(p)
	if err != nil {
		t.Fatal(err)
	}
	if !rules.Match("README.md") {
		t.Fatal("user rule *.md should match README.md")
	}
	if rules.Match("go.sum") {
		t.Fatal("user config must replace the built-in defaults, not merge with them")
	}
}

func TestLoadIgnoreRulesMissingUsesDefaults(t *testing.T) {
	rules, err := LoadIgnoreRules(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatalf("missing config should not error: %v", err)
	}
	if !rules.Match("go.sum") {
		t.Fatal("missing config should fall back to defaults")
	}
}

func TestLoadIgnoreRulesUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "ignore")
	if err := os.WriteFile(p, []byte("*.md\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	rules, err := LoadIgnoreRules(p)
	if err == nil {
		t.Fatal("unreadable config should return an error")
	}
	if rules == nil || !rules.Match("go.sum") {
		t.Fatal("unreadable config should still fall back to defaults")
	}
}

func TestIgnoreConfigPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg-test")
	if got := IgnoreConfigPath(); got != filepath.Join("/tmp/xdg-test", "diffwalk", "ignore") {
		t.Fatalf("IgnoreConfigPath with XDG_CONFIG_HOME = %q", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	got := IgnoreConfigPath()
	if !strings.HasSuffix(got, filepath.Join(".config", "diffwalk", "ignore")) {
		t.Fatalf("IgnoreConfigPath fallback = %q", got)
	}
}

func TestWriteDefaultIgnoreFile(t *testing.T) {
	base := t.TempDir()
	p := filepath.Join(base, "nested", "diffwalk", "ignore")
	if err := WriteDefaultIgnoreFile(p); err != nil {
		t.Fatalf("write should create parents and file: %v", err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "# diffwalk ignore rules") || !strings.Contains(text, "*_test.go") {
		t.Fatalf("generated file missing header or rules:\n%s", text)
	}
	// The written file must parse to the same built-in rules.
	if !ParseIgnoreRules(text).Match("go.sum") {
		t.Fatal("generated file must round-trip to the default rules")
	}
	// A second write must not overwrite the user's edits.
	if err := os.WriteFile(p, []byte("*.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = WriteDefaultIgnoreFile(p)
	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("existing file: err = %v, want os.ErrExist", err)
	}
	data, _ = os.ReadFile(p)
	if string(data) != "*.md\n" {
		t.Fatalf("existing config was overwritten: %q", data)
	}
}

func TestWriteDefaultIgnoreFilePermissionError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	base := t.TempDir()
	parent := filepath.Join(base, "ro")
	if err := os.Mkdir(parent, 0o500); err != nil {
		t.Fatal(err)
	}
	err := WriteDefaultIgnoreFile(filepath.Join(parent, "ignore"))
	if err == nil || errors.Is(err, os.ErrExist) {
		t.Fatalf("write into read-only dir: err = %v, want a permission error", err)
	}
}
