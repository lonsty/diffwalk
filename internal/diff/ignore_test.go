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

func TestIgnoreRuleSourceLinesAndMatchInfo(t *testing.T) {
	text := `# comment
*_test.go
!keep_test.go
vendor/
/pkg/gen.go
`
	r := ParseIgnoreRules(text)
	rules := r.Rules()
	if len(rules) != 4 {
		t.Fatalf("rules = %+v", rules)
	}
	if rules[0].Line != 2 || rules[0].Pattern != "*_test.go" || rules[0].Negate || rules[0].DirOnly || rules[0].Anchored {
		t.Fatalf("rule 0 = %+v", rules[0])
	}
	if rules[1].Line != 3 || rules[1].Pattern != "!keep_test.go" || !rules[1].Negate || rules[1].DirOnly || rules[1].Anchored {
		t.Fatalf("rule 1 = %+v", rules[1])
	}
	if rules[2].Line != 4 || rules[2].Pattern != "vendor/" || rules[2].Negate || !rules[2].DirOnly || rules[2].Anchored {
		t.Fatalf("rule 2 = %+v", rules[2])
	}
	if rules[3].Line != 5 || rules[3].Pattern != "/pkg/gen.go" || rules[3].Negate || rules[3].DirOnly || !rules[3].Anchored {
		t.Fatalf("rule 3 = %+v", rules[3])
	}
	// MatchInfo reports the last matching rule; Match agrees with it.
	m, ok := r.MatchInfo("keep_test.go")
	if !ok || m.Line != 3 || m.Pattern != "!keep_test.go" || !m.Negate || r.Match("keep_test.go") {
		t.Fatalf("keep MatchInfo = %+v ok=%v match=%v", m, ok, r.Match("keep_test.go"))
	}
	m, ok = r.MatchInfo("foo_test.go")
	if !ok || m.Line != 2 || m.Pattern != "*_test.go" || m.Negate || !r.Match("foo_test.go") {
		t.Fatalf("test MatchInfo = %+v ok=%v", m, ok)
	}
	m, ok = r.MatchInfo("a/vendor/x.go")
	if !ok || m.Line != 4 || m.Pattern != "vendor/" {
		t.Fatalf("vendor MatchInfo = %+v ok=%v", m, ok)
	}
	m, ok = r.MatchInfo("pkg/gen.go")
	if !ok || m.Line != 5 || m.Pattern != "/pkg/gen.go" {
		t.Fatalf("anchored MatchInfo = %+v ok=%v", m, ok)
	}
	if _, ok := r.MatchInfo("main.go"); ok || r.Match("main.go") {
		t.Fatal("main.go should not match")
	}
	// Negation after a positive rule wins: the last rule that matches decides.
	r2 := ParseIgnoreRules("*_test.go\n!keep_test.go\n")
	m, ok = r2.MatchInfo("keep_test.go")
	if !ok || m.Line != 2 || !m.Negate || r2.Match("keep_test.go") {
		t.Fatalf("negation override = %+v ok=%v", m, ok)
	}
	// Empty text and nil receivers are safe.
	if got := ParseIgnoreRules("").Rules(); len(got) != 0 {
		t.Fatalf("empty rules = %+v", got)
	}
	var nilRules *IgnoreRules
	if nilRules.Rules() != nil {
		t.Fatal("nil Rules should be nil")
	}
	if _, ok := nilRules.MatchInfo("a_test.go"); ok || nilRules.Match("a_test.go") {
		t.Fatal("nil MatchInfo/Match should be false")
	}
}

func TestRepoIgnoreLayerMergeAndOverrides(t *testing.T) {
	base := ParseIgnoreRulesWithSource("*_test.go\ngo.sum\n", "default")
	local := ParseIgnoreRulesWithSource("!go.sum\n*.md\n", "repo")
	merged := base.Merge(local)
	// Local negation wins over the base rule.
	m, ok := merged.MatchInfo("go.sum")
	if !ok || !m.Negate || m.Source != "repo" || m.Line != 1 {
		t.Fatalf("go.sum match = %+v ok=%v", m, ok)
	}
	if merged.Match("go.sum") {
		t.Fatal("local negation must clear the base low-attention state")
	}
	// Base rule still applies when the local file does not mention the path.
	m, ok = merged.MatchInfo("pkg/x_test.go")
	if !ok || m.Source != "default" || m.Line != 1 {
		t.Fatalf("test match = %+v ok=%v", m, ok)
	}
	m, ok = merged.MatchInfo("notes.md")
	if !ok || m.Source != "repo" || m.Line != 2 {
		t.Fatalf("md match = %+v ok=%v", m, ok)
	}
	// Merge leaves the inputs untouched and is nil safe.
	if base.Match("notes.md") || len(local.Rules()) != 2 {
		t.Fatal("Merge must not mutate its inputs")
	}
	if len((*IgnoreRules)(nil).Merge(nil).Rules()) != 0 {
		t.Fatal("nil merge should be empty")
	}
}

func TestLoadEffectiveIgnoreRules(t *testing.T) {
	global := filepath.Join(t.TempDir(), "ignore")
	repo := t.TempDir()
	// No global, no local: built-in defaults, source default.
	rules, err := LoadEffectiveIgnoreRules(global, repo)
	if err != nil || !rules.Match("go.sum") {
		t.Fatalf("defaults: err=%v", err)
	}
	m, _ := rules.MatchInfo("go.sum")
	if m.Source != "default" {
		t.Fatalf("default source = %q", m.Source)
	}
	// Global replaces defaults (existing semantics).
	if err := os.WriteFile(global, []byte("*.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rules, err = LoadEffectiveIgnoreRules(global, repo)
	if err != nil || rules.Match("go.sum") || !rules.Match("README.md") {
		t.Fatalf("global replace: err=%v", err)
	}
	// Local layers on top of the global file.
	if err := os.WriteFile(RepoIgnorePath(repo), []byte("!README.md\ngo.sum\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rules, err = LoadEffectiveIgnoreRules(global, repo)
	if err != nil {
		t.Fatal(err)
	}
	if rules.Match("README.md") || !rules.Match("go.sum") {
		t.Fatal("local rules must override the global file in both directions")
	}
	m, _ = rules.MatchInfo("go.sum")
	if m.Source != "repo" {
		t.Fatalf("local match source = %q", m.Source)
	}
	// Local directory is reported while the base stays usable.
	if err := os.Remove(RepoIgnorePath(repo)); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(RepoIgnorePath(repo), 0o755); err != nil {
		t.Fatal(err)
	}
	rules, err = LoadEffectiveIgnoreRules(global, repo)
	if err == nil || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("dir local: err=%v", err)
	}
	if rules == nil || !rules.Match("README.md") {
		t.Fatal("base rules should stay usable when the local file is bad")
	}
	// Empty repo dir means no local layer.
	if err := os.Remove(RepoIgnorePath(repo)); err != nil {
		t.Fatal(err)
	}
	if rules, err := LoadEffectiveIgnoreRules(global, ""); err != nil || !rules.Match("README.md") {
		t.Fatalf("empty repoDir: err=%v", err)
	}
}
