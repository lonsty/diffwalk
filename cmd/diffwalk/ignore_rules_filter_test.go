package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIgnoreRulesSourceAndCount(t *testing.T) {
	// Isolated config: default rules only (no global file).
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	dir := ignoreRepo(t, map[string]string{"a.txt": "x\n"})

	// Default-only: all rules have source default.
	code, out, errs := runIgnore(t, dir, "rules", "--source", "default", "--jsonl")
	if code != 0 {
		t.Fatalf("rules --source default: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) == 0 {
		t.Fatal("no default rules")
	}
	for _, ln := range lines {
		var r struct {
			Source string `json:"source"`
		}
		if err := json.Unmarshal([]byte(ln), &r); err != nil || r.Source != "default" {
			t.Fatalf("rule not default: %s", ln)
		}
	}
	// A repo rule plus a global rule, then filter and count.
	writeIgnoreTestFile(t, filepath.Join(cfg, "diffwalk", "ignore"), "*.log\n")
	writeIgnoreTestFile(t, filepath.Join(dir, ".diffwalkignore"), "!docs/**\n")
	code, out, errs = runIgnore(t, dir, "rules", "--source", "global,repo", "--jsonl")
	if code != 0 {
		t.Fatalf("rules --source global,repo: code=%d stderr=%q", code, errs)
	}
	glines := nonEmptyLines(out)
	if len(glines) != 2 || !strings.Contains(glines[0], `"source":"file"`) || !strings.Contains(glines[1], `"source":"repo"`) {
		t.Fatalf("global+repo rules = %q", out)
	}
	// --source repo in text mode prints only the repo rule with the tag.
	code, out, _ = runIgnore(t, dir, "rules", "--source", "repo")
	if code != 0 || !strings.Contains(out, "!docs/**  [repo]") || strings.Contains(out, "*.log") {
		t.Fatalf("repo text = %q", out)
	}
	// --count --json: totals and per-source counts.
	code, out, _ = runIgnore(t, dir, "rules", "--count", "--json")
	var cnt ignoreRulesCountResult
	if err := json.Unmarshal([]byte(out), &cnt); err != nil || code != 0 {
		t.Fatalf("count json: code=%d err=%v out=%q", code, err, out)
	}
	if cnt.Global != 1 || cnt.Repo != 1 || cnt.Total != cnt.Default+cnt.Global+cnt.Repo || cnt.Negated != 1 {
		t.Fatalf("counts = %+v", cnt)
	}
	// --count with --source narrows the counts.
	code, out, _ = runIgnore(t, dir, "rules", "--count", "--json", "--source", "repo")
	cnt = ignoreRulesCountResult{}
	if err := json.Unmarshal([]byte(out), &cnt); err != nil || code != 0 || cnt.Total != 1 || cnt.Repo != 1 || cnt.Default != 0 || cnt.Global != 0 {
		t.Fatalf("filtered counts = %+v code=%d", cnt, code)
	}
	// --count text form (singular for one rule).
	code, out, _ = runIgnore(t, dir, "rules", "--count", "--source", "repo")
	if code != 0 || strings.TrimSpace(out) != "1 rule" {
		t.Fatalf("count text singular = %q", out)
	}
	code, out, _ = runIgnore(t, dir, "rules", "--count")
	if code != 0 || !strings.HasSuffix(strings.TrimSpace(out), " rules") {
		t.Fatalf("count text plural = %q", out)
	}
	// Repeatable --source flags (separate tokens) and --json metadata: the
	// rules array is filtered while source/path/repoPath/repoRules stay whole.
	code, out, _ = runIgnore(t, dir, "rules", "--source", "global", "--source", "repo", "--jsonl")
	if rlines := nonEmptyLines(out); code != 0 || len(rlines) != 2 || !strings.Contains(rlines[0], `"source":"file"`) || !strings.Contains(rlines[1], `"source":"repo"`) {
		t.Fatalf("repeated --source = %d %q", code, out)
	}
	code, out, _ = runIgnore(t, dir, "rules", "--source", "repo", "--json")
	var jr ignoreRulesResult
	if err := json.Unmarshal([]byte(out), &jr); err != nil || code != 0 {
		t.Fatalf("json repo: code=%d err=%v out=%q", code, err, out)
	}
	if len(jr.Rules) != 1 || jr.Rules[0].Source != "repo" || jr.RepoPath == "" || len(jr.RepoRules) != 1 || !jr.Exists {
		t.Fatalf("json filtered = %+v", jr)
	}
	// --source --count (flag-shaped next token) reports the missing value.
	if code, _, errs := runIgnore(t, dir, "rules", "--source", "--count"); code != 2 || !strings.Contains(errs, "needs a value") {
		t.Fatalf("source followed by flag: code=%d errs=%q", code, errs)
	}
	// An all-empty --source list (e.g. `--source=`) is rejected as missing.
	code, out, errs = runIgnore(t, dir, "rules", "--source", "")
	if code != 2 || !strings.Contains(errs, "needs a value") {
		t.Fatalf("empty source: code=%d out=%q errs=%q", code, out, errs)
	}
	// Invalid source / --count --jsonl mutex exit 2.
	code, _, errs = runIgnore(t, dir, "rules", "--source", "bogus")
	if code != 2 || !strings.Contains(errs, "unknown --source") {
		t.Fatalf("bogus source: code=%d errs=%q", code, errs)
	}
	if code, _, _ := runIgnore(t, dir, "rules", "--count", "--jsonl"); code != 2 {
		t.Fatalf("count+jsonl should exit 2, got %d", code)
	}
	if code, _, _ := runIgnore(t, dir, "rules", "--source"); code != 2 {
		t.Fatalf("--source without value should exit 2, got %d", code)
	}
	// Failed stdout writes exit 1 (normal listing and --count alike).
	var errb bytes.Buffer
	c := &ignoreCLI{stdout: failWriter{}, stderr: &errb, dir: dir}
	if code := c.run([]string{"rules"}); code != 1 || errb.Len() == 0 {
		t.Fatalf("rules fail writer: code=%d stderr=%q", code, errb.String())
	}
	errb.Reset()
	c = &ignoreCLI{stdout: failWriter{}, stderr: &errb, dir: dir}
	if code := c.run([]string{"rules", "--count"}); code != 1 || errb.Len() == 0 {
		t.Fatalf("rules --count fail writer: code=%d stderr=%q", code, errb.String())
	}
}

// Completion advertises --count and the --source value hints for ignore rules
// in all three shells.
func TestCompletionIgnoreRulesSourceAndCount(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s: code=%d stderr=%q", shell, code, errs)
		}
		if !strings.Contains(out, "ignore:rules") && !strings.Contains(out, "__fish_seen_subcommand_from ignore; and __fish_seen_subcommand_from rules") {
			t.Fatalf("%s script has no ignore rules completion", shell)
		}
		// The ignore rules flag line/entry must carry --count and --source.
		found := false
		for _, line := range strings.Split(out, "\n") {
			isRulesLine := strings.Contains(line, "ignore:rules") || strings.Contains(line, "__fish_seen_subcommand_from ignore; and __fish_seen_subcommand_from rules")
			if isRulesLine && strings.Contains(line, "--count") && strings.Contains(line, "--source") {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s script missing ignore rules --count/--source line", shell)
		}
		for _, v := range []string{"default", "global", "repo"} {
			if !strings.Contains(out, v) {
				t.Fatalf("%s script missing --source hint %q", shell, v)
			}
		}
	}
}

func writeIgnoreTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
