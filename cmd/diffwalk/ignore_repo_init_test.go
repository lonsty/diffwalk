package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

func TestIgnoreInitRepo(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{"go.sum": "x\n", "notes.md": "md\n"})
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if code, out, errs := runIgnore(t, dir, "init", "--repo"); code != 0 || !strings.Contains(out, "wrote "+filepath.Join(dir, ".diffwalkignore")) {
		t.Fatalf("init --repo: code=%d out=%q stderr=%q", code, out, errs)
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".diffwalkignore"))
	if err != nil || string(raw) != diff.RepoIgnoreTemplate() {
		t.Fatalf("repo template content mismatch: %v\n%s", err, raw)
	}
	// Creating the template must not change any verdict (it has no active rules).
	code, out, errs := runIgnore(t, dir, "check", "go.sum", "notes.md")
	if code != 0 || !strings.Contains(out, "go.sum  low-attention") || !strings.Contains(out, "notes.md  normal") {
		t.Fatalf("check after template: code=%d out=%q stderr=%q", code, out, errs)
	}
	// A second init --repo refuses without overwriting.
	if err := os.WriteFile(filepath.Join(dir, ".diffwalkignore"), []byte("*.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := runIgnore(t, dir, "init", "--repo"); code != 1 || !strings.Contains(errs, "already exists") || !strings.Contains(errs, ".diffwalkignore") {
		t.Fatalf("second init --repo: code=%d stderr=%q", code, errs)
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, ".diffwalkignore")); string(raw) != "*.md\n" {
		t.Fatalf("existing repo ignore overwritten: %q", raw)
	}
	// The global config must be untouched by init --repo.
	cfg := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "diffwalk", "ignore")
	if _, err := os.Stat(cfg); !os.IsNotExist(err) {
		t.Fatalf("init --repo must not create the global config: %v", err)
	}
	// The template is still reported as the repo layer by rules --json.
	if code, out, errs := runIgnore(t, dir, "rules", "--json"); code != 0 {
		t.Fatalf("rules json: code=%d stderr=%q", code, errs)
	} else {
		var rr ignoreRulesResult
		if err := json.Unmarshal([]byte(out), &rr); err != nil {
			t.Fatalf("rules json invalid: %v\n%s", err, out)
		}
		if rr.RepoExists == nil || !*rr.RepoExists || len(rr.RepoRules) != 1 || rr.RepoRules[0].Pattern != "*.md" || rr.RepoRules[0].Source != "repo" {
			t.Fatalf("rules repo layer = %+v", rr)
		}
		found := false
		for _, r := range rr.Rules {
			if r.Pattern == "*.md" && r.Source == "repo" {
				found = true
			}
		}
		if !found {
			t.Fatalf("merged rules missing repo rule: %+v", rr.Rules)
		}
	}
}

func TestIgnoreInitRepoOutsideRepoAndUsage(t *testing.T) {
	outside := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if code, _, errs := runIgnore(t, outside, "init", "--repo"); code != 2 || errs == "" {
		t.Fatalf("init --repo outside repo: code=%d stderr=%q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(outside, ".diffwalkignore")); !os.IsNotExist(err) {
		t.Fatalf("outside repo must not write a file: %v", err)
	}
	dir := ignoreRepo(t, map[string]string{"go.sum": "x\n"})
	for _, args := range [][]string{{"init", "--repo", "extra"}, {"init", "--repo", "--bogus"}} {
		if code, _, errs := runIgnore(t, dir, args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
}

func TestIgnoreRulesRepoExistsFromLayerSnapshot(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{"go.sum": "x\n"})
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// An existing but empty local file must still report repoExists true even
	// though it contributes no rules.
	if err := os.WriteFile(filepath.Join(dir, ".diffwalkignore"), []byte("# comments only\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runIgnore(t, dir, "rules", "--json")
	if code != 0 {
		t.Fatalf("rules json: code=%d stderr=%q", code, errs)
	}
	var rr ignoreRulesResult
	if err := json.Unmarshal([]byte(out), &rr); err != nil {
		t.Fatalf("rules json invalid: %v", err)
	}
	if rr.RepoExists == nil || !*rr.RepoExists {
		t.Fatalf("repoExists = %v, want true for an existing empty file", rr.RepoExists)
	}
	if len(rr.RepoRules) != 0 {
		t.Fatalf("repoRules = %+v, want empty", rr.RepoRules)
	}
	// A directory at the local file keeps the shared "repo ignore config"
	// wording for both rules and check.
	if err := os.Remove(filepath.Join(dir, ".diffwalkignore")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".diffwalkignore"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, _, rulesErrs := runIgnore(t, dir, "rules")
	if !strings.Contains(rulesErrs, "repo ignore config") || !strings.Contains(rulesErrs, "directory") {
		t.Fatalf("rules dir error = %q", rulesErrs)
	}
	_, _, checkErrs := runIgnore(t, dir, "check", "go.sum")
	if !strings.Contains(checkErrs, "repo ignore config") || !strings.Contains(checkErrs, "directory") {
		t.Fatalf("check dir error = %q", checkErrs)
	}
}
