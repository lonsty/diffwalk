package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// ignoreRepo creates a git repository with the given files and returns its
// root directory.
func ignoreRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "master")
	for name, body := range files {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "-A")
	run("commit", "-qm", "base")
	return dir
}

func runIgnore(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	return runIgnoreInput(t, dir, "", args...)
}

func runIgnoreInput(t *testing.T, dir, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	c := &ignoreCLI{stdout: &out, stderr: &errb, stdin: strings.NewReader(stdin), dir: dir}
	code := c.run(args)
	return code, out.String(), errb.String()
}

func TestIgnoreCheckDefaultRules(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{"internal/a.go": "package a\n", "go.sum": "x\n"})
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)

	code, out, errs := runIgnore(t, dir, "check", "go.sum", "internal/a.go")
	if code != 0 {
		t.Fatalf("check: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "go.sum  low-attention  line ") || !strings.Contains(lines[0], "go.sum\n") && !strings.Contains(lines[0], "go.sum") {
		t.Fatalf("check out = %q", out)
	}
	if !strings.Contains(lines[1], "internal/a.go  normal") {
		t.Fatalf("second line = %q", lines[1])
	}
	// The reported line number matches the built-in rules.
	rules := diff.DefaultIgnoreRules().Rules()
	wantLine := 0
	for _, r := range rules {
		if r.Pattern == "go.sum" {
			wantLine = r.Line
		}
	}
	if wantLine == 0 || !strings.Contains(lines[0], "line "+itoaTest(wantLine)+": go.sum") {
		t.Fatalf("default line mismatch: want %d in %q", wantLine, lines[0])
	}

	// Absolute path inside the repo resolves to the same relative path.
	code, out, errs = runIgnore(t, dir, "check", "--json", filepath.Join(dir, "go.sum"))
	if code != 0 {
		t.Fatalf("check abs json: code=%d stderr=%q", code, errs)
	}
	var items []ignoreCheckItem
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("check json invalid: %v\n%s", err, out)
	}
	if len(items) != 1 || items[0].Path != "go.sum" || !items[0].LowAttention || !items[0].Matched || items[0].Line != wantLine || items[0].Pattern != "go.sum" || items[0].Source != "default" {
		t.Fatalf("check json = %+v", items)
	}

	// No match: exit 1, text says normal, JSON lowAttention=false matched=false.
	code, out, errs = runIgnore(t, dir, "check", "internal/a.go")
	if code != 1 || !strings.Contains(out, "normal") {
		t.Fatalf("check normal: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, _ = runIgnore(t, dir, "check", "--json", "internal/a.go")
	if code != 1 {
		t.Fatalf("check normal json code = %d", code)
	}
	items = nil
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 || items[0].LowAttention || items[0].Matched || items[0].Line != 0 || items[0].Pattern != "" {
		t.Fatalf("check normal json = %+v (%v)", items, err)
	}
}

func TestIgnoreCheckUserRulesAndNegation(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{
		"pkg/keep_test.go": "package pkg\n", "pkg/drop_test.go": "package pkg\n", "README.md": "x\n",
	})
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	cfgDir := filepath.Join(cfg, "diffwalk")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	rules := "# user rules\n*_test.go\n!pkg/keep_test.go\n*.md\n"
	if err := os.WriteFile(filepath.Join(cfgDir, "ignore"), []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runIgnore(t, dir, "check", "pkg/keep_test.go", "pkg/drop_test.go", "README.md")
	if code != 0 {
		t.Fatalf("check: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if !strings.Contains(lines[0], "pkg/keep_test.go  not low-attention  line 3: !pkg/keep_test.go") {
		t.Fatalf("negated line = %q", lines[0])
	}
	if !strings.Contains(lines[1], "pkg/drop_test.go  low-attention  line 2: *_test.go") {
		t.Fatalf("drop line = %q", lines[1])
	}
	if !strings.Contains(lines[2], "README.md  low-attention  line 4: *.md") {
		t.Fatalf("md line = %q", lines[2])
	}
	// Only the negated path: no low-attention match -> exit 1.
	code, out, _ = runIgnore(t, dir, "check", "--json", "pkg/keep_test.go")
	if code != 1 {
		t.Fatalf("negated only code = %d", code)
	}
	var items []ignoreCheckItem
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 {
		t.Fatalf("negated json = %+v (%v)", items, err)
	}
	if items[0].LowAttention || !items[0].Matched || items[0].Line != 3 || items[0].Pattern != "!pkg/keep_test.go" || items[0].Source != "file" {
		t.Fatalf("negated json item = %+v", items[0])
	}
}

func TestIgnoreCheckErrors(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{"a.txt": "x\n"})
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if code, _, errs := runIgnore(t, dir, "check"); code != 2 || !strings.Contains(errs, "need at least one path") {
		t.Fatalf("no args: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runIgnore(t, dir, "check", "--bogus", "a.txt"); code != 2 || !strings.Contains(errs, "unknown flag") {
		t.Fatalf("bogus flag: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runIgnore(t, dir, "check", "../outside.txt"); code != 2 || !strings.Contains(errs, "outside the repository") {
		t.Fatalf("outside: code=%d stderr=%q", code, errs)
	}
	// Outside any repository.
	nonRepo := t.TempDir()
	if code, _, errs := runIgnore(t, nonRepo, "check", "a.txt"); code != 2 || errs == "" {
		t.Fatalf("non-repo: code=%d stderr=%q", code, errs)
	}
	// Unknown subcommand and no args use the usage text with exit 2.
	if code, _, errs := runIgnore(t, dir, "bogus"); code != 2 || !strings.Contains(errs, "unknown subcommand") {
		t.Fatalf("unknown sub: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runIgnore(t, dir); code != 2 || !strings.Contains(errs, "usage:") {
		t.Fatalf("no sub: code=%d stderr=%q", code, errs)
	}
	if code, out, _ := runIgnore(t, dir, "help"); code != 0 || !strings.Contains(out, "usage:") {
		t.Fatalf("help: code=%d out=%q", code, out)
	}
	// Subdirectory relative path resolves against the current directory.
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := runIgnore(t, sub, "check", "../go.sum"); code != 0 || !strings.Contains(out, "go.sum  low-attention") {
		t.Fatalf("subdir relative: code=%d out=%q stderr=%q", code, out, errs)
	}
}

func TestIgnoreRulesPathInit(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	wantPath := filepath.Join(cfg, "diffwalk", "ignore")

	// path before init.
	code, out, errs := runIgnore(t, ".", "path")
	if code != 0 || !strings.Contains(out, "path: "+wantPath) || !strings.Contains(out, "exists: no") || !strings.Contains(out, "source: default") {
		t.Fatalf("path text: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, _ = runIgnore(t, ".", "path", "--json")
	var pr ignorePathResult
	if err := json.Unmarshal([]byte(out), &pr); err != nil || code != 0 || pr.Path != wantPath || pr.Exists || pr.Source != "default" {
		t.Fatalf("path json = %+v (%v)", pr, err)
	}

	// rules with defaults.
	code, out, errs = runIgnore(t, ".", "rules", "--json")
	if code != 0 {
		t.Fatalf("rules json: code=%d stderr=%q", code, errs)
	}
	var rr ignoreRulesResult
	if err := json.Unmarshal([]byte(out), &rr); err != nil {
		t.Fatalf("rules json invalid: %v", err)
	}
	if rr.Source != "default" || rr.Exists || rr.Path != wantPath || len(rr.Rules) < 5 {
		t.Fatalf("rules default = %+v", rr)
	}
	found := false
	for _, r := range rr.Rules {
		if r.Pattern == "*_test.go" && r.Line > 0 {
			found = true
		}
	}
	if !found {
		t.Fatalf("rules missing *_test.go: %+v", rr.Rules)
	}
	code, out, errs = runIgnore(t, ".", "rules")
	if code != 0 || !strings.Contains(out, "source: default") || !strings.Contains(out, "path: "+wantPath) || !strings.Contains(out, ": *_test.go") {
		t.Fatalf("rules text: code=%d out=%q stderr=%q", code, out, errs)
	}

	// init writes the default file; a second init refuses without overwriting.
	if code, out, errs := runIgnore(t, ".", "init"); code != 0 || !strings.Contains(out, "wrote "+wantPath) {
		t.Fatalf("init: code=%d out=%q stderr=%q", code, out, errs)
	}
	raw, err := os.ReadFile(wantPath)
	if err != nil || string(raw) != diff.DefaultIgnoreFile() {
		t.Fatalf("init content mismatch: %v", err)
	}
	if code, _, errs := runIgnore(t, ".", "init"); code != 1 || !strings.Contains(errs, "already exists") || !strings.Contains(errs, wantPath) {
		t.Fatalf("second init: code=%d stderr=%q", code, errs)
	}
	// path now reports the file; rules report the file source.
	code, out, _ = runIgnore(t, ".", "path")
	if code != 0 || !strings.Contains(out, "exists: yes") || !strings.Contains(out, "source: file") {
		t.Fatalf("path after init = %q", out)
	}
	code, out, _ = runIgnore(t, ".", "rules", "--json")
	if err := json.Unmarshal([]byte(out), &rr); err != nil || code != 0 || rr.Source != "file" || !rr.Exists {
		t.Fatalf("rules after init = %+v (%v)", rr, err)
	}
	// Extra args and unknown flags are usage errors.
	for _, args := range [][]string{{"rules", "extra"}, {"path", "extra"}, {"init", "extra"}, {"rules", "--bogus"}, {"path", "--bogus"}, {"init", "--bogus"}} {
		if code, _, errs := runIgnore(t, ".", args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
}

func TestIgnoreCheckStdinQuietJSONLNull(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{"internal/a.go": "package a\n", "go.sum": "x\n"})
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	// Newline-separated stdin, blank lines skipped.
	code, out, errs := runIgnoreInput(t, dir, "go.sum\n\ninternal/a.go\n", "check", "--stdin")
	if code != 0 {
		t.Fatalf("stdin: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "go.sum  low-attention") || !strings.Contains(lines[1], "internal/a.go  normal") {
		t.Fatalf("stdin out = %q", out)
	}
	// Positional paths come before stdin paths.
	code, out, _ = runIgnoreInput(t, dir, "go.sum\n", "check", "--stdin", "internal/a.go")
	if code != 0 || !strings.HasPrefix(out, "internal/a.go  normal\n") || !strings.Contains(out, "go.sum  low-attention") {
		t.Fatalf("positional+stdin out = %q", out)
	}
	// --null: input NUL separated, text records NUL terminated.
	code, out, errs = runIgnoreInput(t, dir, "go.sum\x00internal/a.go\x00", "check", "--stdin", "--null")
	if code != 0 {
		t.Fatalf("null stdin: code=%d stderr=%q", code, errs)
	}
	recs := strings.Split(out, "\x00")
	if len(recs) != 3 || recs[2] != "" || !strings.Contains(recs[0], "go.sum  low-attention") || !strings.Contains(recs[1], "internal/a.go  normal") {
		t.Fatalf("null records = %q", recs)
	}
	// NUL mode keeps whitespace in paths verbatim: a name with a trailing
	// space is not trimmed down to a different path.
	weird := "internal/space name .go"
	if err := os.WriteFile(filepath.Join(dir, weird), []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs = runIgnoreInput(t, dir, weird+"\x00", "check", "--stdin", "--null", "--jsonl")
	if code != 1 || errs != "" {
		t.Fatalf("null whitespace path: code=%d stderr=%q out=%q", code, errs, out)
	}
	var wsItem ignoreCheckItem
	if err := json.Unmarshal([]byte(strings.TrimSuffix(out, "\x00")), &wsItem); err != nil || wsItem.Path != weird || wsItem.LowAttention {
		t.Fatalf("null whitespace path jsonl = %+v (%v)", wsItem, err)
	}
	// --quiet: no output, exit code carries the answer.
	code, out, errs = runIgnoreInput(t, dir, "go.sum\n", "check", "--stdin", "--quiet")
	if code != 0 || out != "" || errs != "" {
		t.Fatalf("quiet match: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, errs = runIgnoreInput(t, dir, "internal/a.go\n", "check", "--stdin", "--quiet")
	if code != 1 || out != "" || errs != "" {
		t.Fatalf("quiet no match: code=%d out=%q stderr=%q", code, out, errs)
	}
	// --jsonl emits one JSON object per path.
	code, out, errs = runIgnoreInput(t, dir, "go.sum\n", "check", "--stdin", "--jsonl", "internal/a.go")
	if code != 0 {
		t.Fatalf("jsonl: code=%d stderr=%q", code, errs)
	}
	jlines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(jlines) != 2 {
		t.Fatalf("jsonl lines = %q", jlines)
	}
	var it ignoreCheckItem
	if err := json.Unmarshal([]byte(jlines[0]), &it); err != nil || it.Path != "internal/a.go" || it.LowAttention || it.Matched {
		t.Fatalf("jsonl line 0 = %+v (%v)", it, err)
	}
	if err := json.Unmarshal([]byte(jlines[1]), &it); err != nil || it.Path != "go.sum" || !it.LowAttention || !it.Matched || it.Pattern != "go.sum" {
		t.Fatalf("jsonl line 1 = %+v (%v)", it, err)
	}
	// --jsonl --null: NUL-separated JSON records.
	code, out, errs = runIgnoreInput(t, dir, "", "check", "--jsonl", "--null", "go.sum", "internal/a.go")
	if code != 0 {
		t.Fatalf("jsonl null: code=%d stderr=%q", code, errs)
	}
	recs = strings.Split(out, "\x00")
	if len(recs) != 3 || recs[2] != "" {
		t.Fatalf("jsonl null records = %q", recs)
	}
	for _, r := range recs[:2] {
		if err := json.Unmarshal([]byte(r), &it); err != nil {
			t.Fatalf("jsonl null record %q: %v", r, err)
		}
	}
	// Mutual exclusions and missing paths.
	for _, args := range [][]string{
		{"check", "--json", "--jsonl", "go.sum"},
		{"check", "--null", "--json", "go.sum"},
		{"check", "--quiet", "--json", "go.sum"},
		{"check", "--quiet", "--jsonl", "go.sum"},
		{"check", "--quiet", "--null", "go.sum"},
	} {
		if code, _, errs := runIgnore(t, dir, args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
	if code, _, errs := runIgnoreInput(t, dir, "", "check", "--stdin"); code != 2 || !strings.Contains(errs, "need at least one path") {
		t.Fatalf("empty stdin: code=%d stderr=%q", code, errs)
	}
}

func TestIgnoreCheckSymlinkedCWD(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{"go.sum": "x\n", "a.txt": "x\n"})
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	code, out, errs := runIgnore(t, link, "check", "go.sum", filepath.Join(link, "go.sum"))
	if code != 0 || !strings.Contains(out, "go.sum  low-attention") || !strings.Contains(out, "go.sum  low-attention  line ") {
		t.Fatalf("symlinked cwd: code=%d out=%q stderr=%q", code, out, errs)
	}
	if strings.Count(out, "outside the repository") > 0 || errs != "" {
		t.Fatalf("symlinked cwd errored: out=%q errs=%q", out, errs)
	}
}

func TestIgnoreCheckUnreadableConfigFails(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{"go.sum": "x\n"})
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	cfgDir := filepath.Join(cfg, "diffwalk")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A directory at the config path is reported, not treated as defaults.
	if err := os.Mkdir(filepath.Join(cfgDir, "ignore"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := runIgnore(t, dir, "check", "go.sum"); code != 2 || !strings.Contains(errs, "directory") {
		t.Fatalf("dir config check: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runIgnore(t, dir, "path"); code != 1 || !strings.Contains(errs, "directory") {
		t.Fatalf("dir config path: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runIgnore(t, dir, "rules"); code != 1 || !strings.Contains(errs, "directory") {
		t.Fatalf("dir config rules: code=%d stderr=%q", code, errs)
	}
	os.Remove(filepath.Join(cfgDir, "ignore"))
	// An unreadable (mode 000) config file fails check with exit 2 rather than
	// labeling default rules as file rules.
	if err := os.WriteFile(filepath.Join(cfgDir, "ignore"), []byte("*.md\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() != 0 {
		code, out, errs := runIgnore(t, dir, "check", "--json", "go.sum")
		if code != 2 || out != "" || errs == "" {
			t.Fatalf("unreadable config check: code=%d out=%q errs=%q", code, out, errs)
		}
	}
	os.Chmod(filepath.Join(cfgDir, "ignore"), 0o644)
}

func itoaTest(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
