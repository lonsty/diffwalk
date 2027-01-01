package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runStats(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	c := &statsCLI{stdout: &out, stderr: &errb, dir: dir}
	code := c.run(args)
	return code, out.String(), errb.String()
}

// newStatsRepo builds a repository with a feature branch carrying an
// attention file at the root, an attention file in a nested directory, two
// low-attention files and a binary file. The DIFFWALK_HOME and config dirs
// are fresh per call so tests see the built-in ignore rules.
func newStatsRepo(t *testing.T) (dir, home string) {
	t.Helper()
	home = t.TempDir()
	cfg := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	dir = t.TempDir()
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
	write := func(name string, body []byte) {
		t.Helper()
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "master")
	write("a.txt", []byte("one\ntwo\n"))
	write("sub/b.txt", []byte("beta\n"))
	write("go.sum", []byte("x v1 h1:old\n"))
	write("pkg/x_test.go", []byte("package pkg\n"))
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	write("a.txt", []byte("one\nTWO\nthree\n"))           // 2 added, 1 deleted
	write("sub/b.txt", []byte("beta\nmore\n"))            // 1 added
	write("pkg/x_test.go", []byte("package pkg\n// c\n")) // low-attention, 1 added
	write("go.sum", []byte("x v1 h1:new\n"))              // low-attention, 1 added 1 deleted
	write("z.txt", []byte("root\n"))                      // untracked root file, 1 added? untracked = 0 lines
	write("bin.dat", []byte{0, 1, 2, 3})                  // untracked binary
	run("add", "-A")
	run("commit", "-qm", "feature")
	return dir, home
}

func TestStatsTextAndSplit(t *testing.T) {
	dir, home := newStatsRepo(t)
	code, out, errs := runStats(t, dir)
	if code != 0 {
		t.Fatalf("stats: code=%d stderr=%q\n%s", code, errs, out)
	}
	// 5 files: a.txt, sub/b.txt, pkg/x_test.go, go.sum (low), plus bin.dat and z.txt...
	for _, want := range []string{
		"files     : ",
		"(2 low-attention)",
		"attention : 4 files  (",
		"low       : 2 files  (",
		"\nadded     : +",
		"\ndeleted   : -",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\ndir ") {
		t.Fatalf("text output without --by-dir printed a table:\n%s", out)
	}
	// Read-only: no database was created.
	if entries, _ := os.ReadDir(home); len(entries) != 0 {
		t.Fatalf("stats wrote into DIFFWALK_HOME: %v", entries)
	}
}

func TestStatsJSON(t *testing.T) {
	dir, _ := newStatsRepo(t)
	code, out, errs := runStats(t, dir, "--json")
	if code != 0 {
		t.Fatalf("stats --json: code=%d stderr=%q", code, errs)
	}
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if res.Files.Total != 6 {
		t.Fatalf("total = %d, want 6 (a, sub/b, pkg/x_test, go.sum, z, bin)\n%s", res.Files.Total, out)
	}
	if res.Files.LowAttention != 2 || res.Low.Files != 2 {
		t.Fatalf("low = %+v files=%+v", res.Low, res.Files)
	}
	if res.Attention.Files+res.Low.Files != res.Files.Total {
		t.Fatalf("split does not sum to total: %+v + %+v != %d", res.Attention, res.Low, res.Files.Total)
	}
	if res.Added != res.Attention.Added+res.Low.Added || res.Deleted != res.Attention.Deleted+res.Low.Deleted {
		t.Fatalf("added/deleted do not sum: %+v %+v", res, res.Attention)
	}
	if res.Base == "" || res.Compare == "" || res.Head == "" {
		t.Fatalf("missing refs: %+v", res)
	}
	if strings.Contains(out, `"dirs"`) {
		t.Fatalf("dirs present without --by-dir:\n%s", out)
	}
	if res.Attention.Added != 4 || res.Attention.Deleted != 1 {
		t.Fatalf("attention lines = %+v, want +4 -1 (a +2 -1, sub/b +1, z +1)", res.Attention)
	}
	if res.Low.Added != 2 || res.Low.Deleted != 1 {
		t.Fatalf("low lines = %+v, want +2 -1", res.Low)
	}
}

func TestStatsByDir(t *testing.T) {
	dir, _ := newStatsRepo(t)
	code, out, errs := runStats(t, dir, "--by-dir")
	if code != 0 {
		t.Fatalf("stats --by-dir: code=%d stderr=%q", code, errs)
	}
	// Layout: a.txt and z.txt and bin.dat at root (.), sub/b.txt under sub,
	// pkg/x_test.go under pkg, go.sum at root.
	if !strings.Contains(out, "\ndir ") || !strings.Contains(out, "\n.  ") && !strings.Contains(out, "\n.") {
		t.Fatalf("missing --by-dir table:\n%s", out)
	}
	if !strings.Contains(out, "\nsub") || !strings.Contains(out, "\npkg") {
		t.Fatalf("missing sub/pkg rows:\n%s", out)
	}
	if strings.Index(out, "\npkg") > strings.Index(out, "\nsub") {
		t.Fatalf("dir rows not sorted ascending:\n%s", out)
	}
	// JSON with --by-dir has dirs sorted by name and sums that match totals.
	code, jout, _ := runStats(t, dir, "--json", "--by-dir")
	if code != 0 {
		t.Fatalf("stats --json --by-dir failed")
	}
	var res statsResult
	if err := json.Unmarshal([]byte(jout), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, jout)
	}
	if res.Dirs == nil || len(*res.Dirs) != 3 {
		t.Fatalf("dirs = %+v", res.Dirs)
	}
	dirRows := *res.Dirs
	wantOrder := []string{".", "pkg", "sub"}
	files, added, deleted, low := 0, 0, 0, 0
	for i, d := range dirRows {
		if d.Dir != wantOrder[i] {
			t.Fatalf("dir order = %+v, want %v", dirRows, wantOrder)
		}
		files += d.Files
		added += d.Added
		deleted += d.Deleted
		low += d.LowAttention
	}
	if files != res.Files.Total || added != res.Added || deleted != res.Deleted || low != res.Files.LowAttention {
		t.Fatalf("dir sums (%d,%d,%d,%d) != totals %+v", files, added, deleted, low, res)
	}
	if dirRows[0].Dir != "." || dirRows[0].Files != 4 || dirRows[0].LowAttention != 1 {
		t.Fatalf("root row = %+v, want . with 4 files (a.txt, z.txt, bin.dat, go.sum) and 1 low", dirRows[0])
	}
	if dirRows[1].Dir != "pkg" || dirRows[1].LowAttention != 1 {
		t.Fatalf("pkg row = %+v", dirRows[1])
	}
}

func TestStatsNoChange(t *testing.T) {
	dir, _ := newStatsRepo(t)
	code, out, errs := runStats(t, dir, "--base", "master", "--head", "master")
	if code != 0 || out != "no files\n" {
		t.Fatalf("empty: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, jout, errs := runStats(t, dir, "--base", "master", "--head", "master", "--json", "--by-dir")
	if code != 0 {
		t.Fatalf("empty json: code=%d stderr=%q", code, errs)
	}
	var res statsResult
	if err := json.Unmarshal([]byte(jout), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, jout)
	}
	if res.Files.Total != 0 || res.Added != 0 || res.Deleted != 0 || res.Dirs == nil || len(*res.Dirs) != 0 {
		t.Fatalf("empty json = %+v (%s)", res, jout)
	}
	if !strings.Contains(jout, `"dirs": []`) {
		t.Fatalf("empty --by-dir JSON should carry an empty dirs array:\n%s", jout)
	}
}

func TestStatsBranchNamedHelpAndNoMainFallback(t *testing.T) {
	dir, _ := newStatsRepo(t)
	// A branch literally named "help" must be usable as --base (the old
	// all-args help scan swallowed it).
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("branch", "help", "master")
	code, out, errs := runStats(t, dir, "--base", "help", "--head", "master")
	if code != 0 || out != "no files\n" {
		t.Fatalf("--base help: code=%d out=%q errs=%q", code, out, errs)
	}
	// A repository whose only branch is not main/master (AutoBase is empty)
	// compares HEAD with the working tree like the TUI.
	trunk := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "trunk"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = trunk
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(trunk, "a.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runT := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = trunk
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runT("add", "-A")
	runT("commit", "-qm", "base")
	if err := os.WriteFile(filepath.Join(trunk, "a.txt"), []byte("x\ny\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs = runStats(t, trunk)
	if code != 0 || !strings.Contains(out, "files     : 1") {
		t.Fatalf("no main/master repo: code=%d out=%q errs=%q", code, out, errs)
	}
	// --help anywhere is still help.
	if code, out, _ := runStats(t, trunk, "--help"); code != 0 || !strings.Contains(out, "usage:") {
		t.Fatalf("--help: code=%d out=%q", code, out)
	}
	// JSON carries usable revs alongside the display labels.
	code, jout, _ := runStats(t, trunk, "--json")
	if code != 0 {
		t.Fatalf("json failed: %s", jout)
	}
	var res statsResult
	if err := json.Unmarshal([]byte(jout), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if res.BaseRev == "" || res.HeadRev != "" {
		t.Fatalf("revs = base %q head %q (working-tree head must stay empty)", res.BaseRev, res.HeadRev)
	}
	cmd := exec.Command("git", "rev-parse", "--verify", res.BaseRev+"^{commit}")
	cmd.Dir = trunk
	if out, err := cmd.Output(); err != nil || strings.TrimSpace(string(out)) == "" {
		t.Fatalf("baseRev %q is not a resolvable commit: %v %s", res.BaseRev, err, out)
	}
}

func TestStatsDirTableWideNames(t *testing.T) {
	res := statsResult{
		Files: statsFilesJSON{Total: 1}, Added: 1,
		Attention: statsGroupJSON{Files: 1, Added: 1},
	}
	list := []statsDirJSON{
		{Dir: ".", Files: 1, Added: 1},
		{Dir: "文档", Files: 1, Added: 1},
	}
	res.Dirs = &list
	out := renderStatsText(res, true, false, false)
	// The table must not panic and the wide directory row must keep the
	// "dir" column aligned: both rows start at column 0 and numbers follow.
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) < 3 {
		t.Fatalf("short output: %q", out)
	}
	if !strings.HasPrefix(lines[len(lines)-1], "文档") {
		t.Fatalf("wide dir row missing: %q", lines[len(lines)-1])
	}
}

func TestStatsUsageAndHelp(t *testing.T) {
	dir, _ := newStatsRepo(t)
	for _, args := range [][]string{{"--bogus"}, {"extra"}, {"--scope", "x"}, {"--base"}, {"--head", " "}} {
		code, out, errs := runStats(t, dir, args...)
		if code != 2 || out != "" || errs == "" {
			t.Fatalf("args %v: code=%d out=%q errs=%q", args, code, out, errs)
		}
	}
	for _, a := range []string{"help", "-h", "--help"} {
		code, out, errs := runStats(t, dir, a)
		if code != 0 || !strings.Contains(out, "usage:") || errs != "" {
			t.Fatalf("%s: code=%d out=%q errs=%q", a, code, out, errs)
		}
	}
}

func TestStatsOutsideRepo(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	outside := t.TempDir()
	code, out, errs := runStats(t, t.TempDir(), "--json")
	_ = out
	if code != 1 || !strings.Contains(errs, "diffwalk stats") {
		t.Fatalf("outside repo: code=%d out=%q errs=%q", code, out, errs)
	}
	_ = outside
}

func statsDirOrder(t *testing.T, dir string, args ...string) []string {
	t.Helper()
	code, out, errs := runStats(t, dir, args...)
	if code != 0 {
		t.Fatalf("stats %v: code=%d stderr=%q", args, code, errs)
	}
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Dirs == nil {
		t.Fatalf("stats %v json: %v\n%s", args, err, out)
	}
	order := make([]string, len(*res.Dirs))
	for i, d := range *res.Dirs {
		order[i] = d.Dir
	}
	return order
}

// --sort orders the --by-dir rows by the chosen count (descending) with the
// name ascending tie break; --reverse flips the result in text and JSON.
func TestStatsSortAndReverse(t *testing.T) {
	dir, _ := newStatsRepo(t)
	// Fixture: "." has 4 files (+3 -2), pkg 1 file (+1 -0), sub 1 file
	// (+1 -0). files: "." first, pkg/sub tie -> name ascending.
	if got := statsDirOrder(t, dir, "--by-dir", "--json", "--sort", "files"); strings.Join(got, ",") != ".,pkg,sub" {
		t.Fatalf("sort files = %v", got)
	}
	if got := statsDirOrder(t, dir, "--by-dir", "--json", "--sort", "added"); strings.Join(got, ",") != ".,pkg,sub" {
		t.Fatalf("sort added = %v", got)
	}
	// deleted: "." has 2 deleted, pkg/sub 0 -> "." first, tie by name.
	if got := statsDirOrder(t, dir, "--by-dir", "--json", "--sort", "deleted"); strings.Join(got, ",") != ".,pkg,sub" {
		t.Fatalf("sort deleted = %v", got)
	}
	// Default path order is the same here; reverse flips it.
	if got := statsDirOrder(t, dir, "--by-dir", "--json", "--reverse"); strings.Join(got, ",") != "sub,pkg,." {
		t.Fatalf("reverse default = %v", got)
	}
	// Reverse after files sort: pkg/sub tie reversed -> sub then pkg, then ".".
	if got := statsDirOrder(t, dir, "--by-dir", "--json", "--sort", "files", "--reverse"); strings.Join(got, ",") != "sub,pkg,." {
		t.Fatalf("sort files reverse = %v", got)
	}
	// Text table rows follow the same order.
	code, out, errs := runStats(t, dir, "--by-dir", "--sort", "path", "--reverse")
	if code != 0 {
		t.Fatalf("text reverse: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	var names []string
	for _, ln := range lines {
		f := strings.Fields(ln)
		if len(f) > 0 && (f[0] == "." || f[0] == "pkg" || f[0] == "sub") {
			names = append(names, f[0])
		}
	}
	if strings.Join(names, ",") != "sub,pkg,." {
		t.Fatalf("text reverse order = %v\n%s", names, out)
	}
	// --sort without --by-dir is accepted and changes nothing visible.
	if code, out2, errs := runStats(t, dir, "--sort", "files"); code != 0 || !strings.Contains(out2, "files     :") {
		t.Fatalf("sort without by-dir: code=%d stderr=%q", code, errs)
	}
	// Unknown sort exits 2.
	for _, args := range [][]string{{"--sort", "bogus"}, {"--sort", "path", "--reverse", "--bogus"}} {
		if code, _, errs := runStats(t, dir, args...); code != 2 || !strings.Contains(errs, "diffwalk stats") {
			t.Fatalf("args %v: code=%d errs=%q", args, code, errs)
		}
	}
	if code, _, errs := runStats(t, dir, "--sort", "bogus"); code != 2 || !strings.Contains(errs, "unknown --sort") {
		t.Fatalf("unknown sort message: code=%d errs=%q", code, errs)
	}
}

// --depth groups by the first N path segments; root files stay under "." and
// shallow files use their parent directory.
func TestStatsByDirDepth(t *testing.T) {
	dir := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		t.Helper()
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "master")
	write("main.go", "package main\n")
	write("internal/ui/a.go", "package ui\n")
	write("internal/ui/sub/b.go", "package sub\n")
	write("internal/git/c.go", "package git\n")
	write("pkg/x_test.go", "package pkg\n")
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	write("main.go", "package main\nvar x = 1\n")
	write("internal/ui/a.go", "package ui\nvar a = 1\n")
	write("internal/ui/sub/b.go", "package sub\nvar b = 1\n")
	write("internal/git/c.go", "package git\nvar c = 1\n")
	write("pkg/x_test.go", "package pkg\nvar t = 1\n")
	run("add", "-A")
	run("commit", "-qm", "feature")

	depthDirs := func(jsonOut string) []statsDirJSON {
		t.Helper()
		var res statsResult
		if err := json.Unmarshal([]byte(jsonOut), &res); err != nil || res.Dirs == nil {
			t.Fatalf("json: %v\n%s", err, jsonOut)
		}
		return *res.Dirs
	}
	// depth 1 (default) groups by the first segment: internal has 3 files,
	// pkg 1 (low), "." 1.
	code, out, errs := runStats(t, dir, "--by-dir", "--json")
	if code != 0 {
		t.Fatalf("default: code=%d errs=%q", code, errs)
	}
	rows := depthDirs(out)
	if len(rows) != 3 || rows[0].Dir != "." || rows[1].Dir != "internal" || rows[1].Files != 3 || rows[2].Dir != "pkg" || rows[2].LowAttention != 1 {
		t.Fatalf("depth 1 rows = %+v", rows)
	}
	// depth 2: internal splits into internal/git and internal/ui (ui has the
	// nested sub/b.go too, so 2 files).
	code, out, errs = runStats(t, dir, "--by-dir", "--depth", "2", "--json")
	if code != 0 {
		t.Fatalf("depth 2: code=%d errs=%q", code, errs)
	}
	rows = depthDirs(out)
	byDir := map[string]statsDirJSON{}
	for _, r := range rows {
		byDir[r.Dir] = r
	}
	if len(rows) != 4 {
		t.Fatalf("depth 2 rows = %+v", rows)
	}
	if byDir["."].Files != 1 || byDir["internal/git"].Files != 1 || byDir["internal/ui"].Files != 2 || byDir["pkg"].Files != 1 || byDir["pkg"].LowAttention != 1 {
		t.Fatalf("depth 2 byDir = %+v", byDir)
	}
	// depth 3: sub/b.go splits out; internal/ui keeps a.go only.
	code, out, errs = runStats(t, dir, "--by-dir", "--depth", "3", "--json")
	if code != 0 {
		t.Fatalf("depth 3: code=%d errs=%q", code, errs)
	}
	rows = depthDirs(out)
	byDir = map[string]statsDirJSON{}
	for _, r := range rows {
		byDir[r.Dir] = r
	}
	if byDir["internal/ui"].Files != 1 || byDir["internal/ui/sub"].Files != 1 || len(rows) != 5 {
		t.Fatalf("depth 3 rows = %+v", rows)
	}
	// Depth larger than any path equals the full parent directory grouping.
	code, out, errs = runStats(t, dir, "--by-dir", "--depth", "99", "--json")
	if code != 0 {
		t.Fatalf("depth 99: code=%d errs=%q", code, errs)
	}
	if got := depthDirs(out); len(got) != 5 {
		t.Fatalf("depth 99 rows = %+v", got)
	}
	// Text output uses the same depth grouping.
	code, out, errs = runStats(t, dir, "--by-dir", "--depth", "2")
	if code != 0 || !strings.Contains(out, "internal/ui") || !strings.Contains(out, "internal/git") || strings.Contains(out, "\ninternal  ") {
		t.Fatalf("depth 2 text: code=%d errs=%q\n%s", code, errs, out)
	}
	// Usage errors: --depth without --by-dir and bad values.
	for _, args := range [][]string{
		{"--depth", "2"},
		{"--by-dir", "--depth", "0"},
		{"--by-dir", "--depth", "-1"},
		{"--by-dir", "--depth", "abc"},
		{"--by-dir", "--depth", "1.5"},
		{"--by-dir", "--depth="},
	} {
		code, out, errs := runStats(t, dir, args...)
		if code != 2 || out != "" || errs == "" {
			t.Fatalf("args %v: code=%d out=%q errs=%q", args, code, out, errs)
		}
	}
}

func TestStatsSortLowAndReverse(t *testing.T) {
	dir, _ := newStatsRepo(t)
	// Fixture low counts per first-segment dir: "." has 1 (go.sum), pkg has 1
	// (x_test.go), sub has 0. low descending ties by name: "." then pkg, then
	// sub.
	if got := statsDirOrder(t, dir, "--by-dir", "--json", "--sort", "low"); strings.Join(got, ",") != ".,pkg,sub" {
		t.Fatalf("sort low = %v", got)
	}
	if got := statsDirOrder(t, dir, "--by-dir", "--json", "--sort", "low", "--reverse"); strings.Join(got, ",") != "sub,pkg,." {
		t.Fatalf("sort low --reverse = %v", got)
	}
	// The text table follows the same order.
	code, out, errs := runStats(t, dir, "--by-dir", "--sort", "low")
	if code != 0 {
		t.Fatalf("text sort low: code=%d errs=%q", code, errs)
	}
	if i, j, k := strings.Index(out, "\n. "), strings.Index(out, "\npkg"), strings.Index(out, "\nsub"); i < 0 || j < 0 || k < 0 || !(i < j && j < k) {
		t.Fatalf("text order wrong:\n%s", out)
	}
	// Completion offers the new value and flag in every shell script.
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e bytes.Buffer
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s: code=%d errs=%q", shell, code, e.String())
		}
		script := o.String()
		// Every shell must mention --depth and the low sort key for stats.
		if !strings.Contains(script, "--depth") || !strings.Contains(script, "deleted low") {
			t.Fatalf("completion %s missing stats --depth or low:\n%s", shell, script)
		}
	}
}

func TestStatsDirKeyDepth(t *testing.T) {
	cases := []struct {
		path  string
		depth int
		want  string
	}{
		{"main.go", 1, "."},
		{"main.go", 3, "."},
		{"a/b.go", 1, "a"},
		{"a/b.go", 2, "a"},
		{"a/b.go", 5, "a"},
		{"a/b/c.go", 1, "a"},
		{"a/b/c.go", 2, "a/b"},
		{"a/b/c.go", 3, "a/b"},
		{"a/b/c.go", 0, "a"},
		{"a/b/c.go", -3, "a"},
		{"internal/ui/sub/x.go", 3, "internal/ui/sub"},
	}
	for _, c := range cases {
		if got := statsDirKeyDepth(c.path, c.depth); got != c.want {
			t.Fatalf("statsDirKeyDepth(%q, %d) = %q, want %q", c.path, c.depth, got, c.want)
		}
	}
}
