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
	"github.com/lonsty/diffwalk/internal/store"
)

type markRepo struct {
	dir  string
	home string
	cfg  string
}

// newMarkRepo builds a repo with master and feature/x changing a.txt and
// b.txt, plus a low-attention test file.
func newMarkRepo(t *testing.T) markRepo {
	t.Helper()
	home := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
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
	write := func(name, body string) {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "master")
	write("a.txt", "one\ntwo\n")
	write("b.txt", "beta\n")
	write("pkg/x_test.go", "package pkg\n")
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	write("a.txt", "one\nTWO\n")
	write("b.txt", "beta changed\n")
	write("pkg/x_test.go", "package pkg\n// changed\n")
	run("add", "-A")
	run("commit", "-qm", "feature")
	return markRepo{dir: dir, home: home, cfg: cfg}
}

func runMark(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	c := &markCLI{stdout: &out, stderr: &errb, dir: dir}
	code := c.run(args)
	return code, out.String(), errb.String()
}

func TestMarkListInitialAndFilters(t *testing.T) {
	r := newMarkRepo(t)
	code, out, errs := runMark(t, r.dir, "list")
	if code != 0 {
		t.Fatalf("list: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("list lines = %d: %q", len(lines), out)
	}
	for _, ln := range lines {
		if !strings.HasPrefix(ln, "unreviewed  ") {
			t.Fatalf("initial line = %q", ln)
		}
	}
	if !strings.Contains(out, "pkg/x_test.go") || !strings.Contains(out, "  low") {
		t.Fatalf("low-attention marker missing: %q", out)
	}
	code, out, errs = runMark(t, r.dir, "list", "--low-attention")
	if code != 0 || strings.Count(strings.TrimSpace(out), "\n") != 0 || !strings.Contains(out, "pkg/x_test.go") {
		t.Fatalf("--low-attention: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, errs = runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("list json: code=%d stderr=%q", code, errs)
	}
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("list json invalid: %v\n%s", err, out)
	}
	if res.Total != 3 || res.Reviewed != 0 || res.Unreviewed != 3 || res.Compare != "two-dot" || res.Scope == "" || res.Base == "" || len(res.Files) != 3 {
		t.Fatalf("list json = %+v", res)
	}
	found := false
	for _, f := range res.Files {
		if f.Path == "a.txt" && f.Status == "M" && f.Added == 1 && f.Deleted == 1 && !f.Reviewed && !f.LowAttention {
			found = true
		}
		if f.Path == "pkg/x_test.go" && !f.LowAttention {
			t.Fatalf("x_test.go should be low-attention: %+v", f)
		}
	}
	if !found {
		t.Fatalf("a.txt entry wrong: %+v", res.Files)
	}
	// Read-only: a second list shows the same JSON.
	_, out2, _ := runMark(t, r.dir, "list", "--json")
	if out2 != out {
		t.Fatalf("list changed between calls:\n%s\n%s", out, out2)
	}
	// Mutually exclusive filters and unexpected args.
	if code, _, errs := runMark(t, r.dir, "list", "--reviewed", "--unreviewed"); code != 2 || !strings.Contains(errs, "mutually exclusive") {
		t.Fatalf("exclusive filters: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "list", "extra"); code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("extra arg: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "list", "--scope", "master...feature/x"); code != 2 || !strings.Contains(errs, "--scope is not supported") {
		t.Fatalf("--scope: code=%d stderr=%q", code, errs)
	}
}

func TestMarkAddRemoveClearAndStoreParity(t *testing.T) {
	r := newMarkRepo(t)
	// add a.txt
	code, out, errs := runMark(t, r.dir, "add", "a.txt")
	if code != 0 || !strings.Contains(out, "a.txt reviewed") {
		t.Fatalf("add: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, _ = runMark(t, r.dir, "list", "--reviewed")
	if code != 0 || !strings.Contains(out, "reviewed  M  a.txt") || strings.Contains(out, "b.txt") {
		t.Fatalf("list --reviewed = %q", out)
	}
	code, out, _ = runMark(t, r.dir, "list", "--unreviewed", "--json")
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Total != 2 || res.Reviewed != 1 || res.Unreviewed != 2 {
		// Counts cover every changed file (1 reviewed, 2 unreviewed); Total is
		// the number of listed (filtered) files.
		t.Fatalf("list --unreviewed json = %+v (%v)", res, err)
	}
	for _, f := range res.Files {
		if f.Path == "a.txt" || f.Reviewed {
			t.Fatalf("unreviewed json listed %+v", f)
		}
	}
	// Store parity: LoadMarks (the TUI path) sees a.txt as reviewed with the
	// same fingerprint.
	repo, err := discoverFromDir(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	files, err := repo.ListChangedOpts(spec.mode, spec.baseRef.Rev(), spec.head.Rev(), diff.DefaultIgnoreRules().Match, false)
	if err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(files))
	for _, f := range files {
		paths = append(paths, f.Path)
	}
	fps := store.PathFingerprints(repo, spec.base, spec.head, paths)
	got := db.LoadMarks(spec.key, paths, fps)
	db.Close()
	if !got["a.txt"] || got["b.txt"] || got["pkg/x_test.go"] {
		t.Fatalf("LoadMarks = %v", got)
	}
	// Fingerprint invalidation: modifying a.txt makes its mark stale.
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\nchanged again\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runMark(t, r.dir, "list", "--reviewed")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("after edit list --reviewed = %q", out)
	}

	// add --all --json
	code, out, errs = runMark(t, r.dir, "add", "--all", "--json")
	if code != 0 {
		t.Fatalf("add --all: code=%d stderr=%q", code, errs)
	}
	var setRes markSetResult
	if err := json.Unmarshal([]byte(out), &setRes); err != nil || setRes.Action != "marked" || setRes.Count != 3 || len(setRes.Paths) != 3 || setRes.DryRun {
		t.Fatalf("add --all json = %+v (%v)", setRes, err)
	}
	// remove a.txt keeps the others
	code, out, errs = runMark(t, r.dir, "remove", "a.txt")
	if code != 0 || !strings.Contains(out, "a.txt unreviewed") {
		t.Fatalf("remove: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, _ = runMark(t, r.dir, "list", "--json")
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Reviewed != 2 || res.Unreviewed != 1 {
		t.Fatalf("after remove list = %+v (%v)", res, err)
	}
	// clear removes every mark (a.txt was removed above, so it has no row).
	code, out, errs = runMark(t, r.dir, "clear", "--json")
	if code != 0 {
		t.Fatalf("clear: code=%d stderr=%q", code, errs)
	}
	if err := json.Unmarshal([]byte(out), &setRes); err != nil || setRes.Action != "unmarked" || setRes.Count != 2 {
		t.Fatalf("clear json = %+v (%v)", setRes, err)
	}
	code, out, _ = runMark(t, r.dir, "list", "--reviewed")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("after clear list --reviewed = %q", out)
	}
}

func TestMarkDryRunAndErrors(t *testing.T) {
	r := newMarkRepo(t)
	// dry-run add does not write.
	code, out, errs := runMark(t, r.dir, "add", "a.txt", "--dry-run")
	if code != 0 || !strings.Contains(out, "a.txt would be reviewed") {
		t.Fatalf("dry-run add: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, _ = runMark(t, r.dir, "list", "--reviewed")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("dry-run wrote marks: %q", out)
	}
	code, out, _ = runMark(t, r.dir, "add", "a.txt", "--dry-run", "--json")
	var setRes markSetResult
	if err := json.Unmarshal([]byte(out), &setRes); err != nil || code != 0 || !setRes.DryRun || setRes.Count != 1 {
		t.Fatalf("dry-run json = %+v (%v)", setRes, err)
	}
	// dry-run clear
	runMark(t, r.dir, "add", "--all")
	code, out, _ = runMark(t, r.dir, "clear", "--dry-run")
	if code != 0 || !strings.Contains(out, "would be unmarked") {
		t.Fatalf("dry-run clear = %q (code=%d)", out, code)
	}
	code, out, _ = runMark(t, r.dir, "list", "--reviewed", "--json")
	var listRes markListResult
	if err := json.Unmarshal([]byte(out), &listRes); err != nil || code != 0 || listRes.Reviewed != 3 || listRes.Total != 3 {
		t.Fatalf("dry-run clear removed marks: code=%d json=%+v (%v)", code, listRes, err)
	}

	// Unknown path, --all with paths, missing target.
	if code, _, errs := runMark(t, r.dir, "add", "missing.txt"); code != 2 || !strings.Contains(errs, "not a changed file") {
		t.Fatalf("missing path: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "add", "--all", "a.txt"); code != 2 || !strings.Contains(errs, "mutually exclusive") {
		t.Fatalf("--all+path: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "add"); code != 2 || !strings.Contains(errs, "need at least one") {
		t.Fatalf("no target: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "remove", "--scope", "x"); code != 2 || !strings.Contains(errs, "--scope is not supported") {
		t.Fatalf("--scope remove: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "clear", "extra"); code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("clear extra: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "bogus"); code != 2 || !strings.Contains(errs, "unknown subcommand") {
		t.Fatalf("unknown sub: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir); code != 2 || !strings.Contains(errs, "usage:") {
		t.Fatalf("no args: code=%d stderr=%q", code, errs)
	}
	if code, out, _ := runMark(t, r.dir, "help"); code != 0 || !strings.Contains(out, "usage:") {
		t.Fatalf("help: code=%d out=%q", code, out)
	}
	// Duplicate paths are deduplicated.
	code, out, _ = runMark(t, r.dir, "add", "a.txt", "a.txt", "--json")
	if code != 0 {
		t.Fatalf("dup add: code=%d", code)
	}
	if err := json.Unmarshal([]byte(out), &setRes); err != nil || setRes.Count != 1 {
		t.Fatalf("dup add json = %+v (%v)", setRes, err)
	}
	// Outside a repo fails with exit 1.
	nonRepo := t.TempDir()
	if code, _, errs := runMark(t, nonRepo, "list"); code != 1 || errs == "" {
		t.Fatalf("non-repo: code=%d stderr=%q", code, errs)
	}
}

func TestMarkListEmptyWhenNoChanges(t *testing.T) {
	r := newMarkRepo(t)
	// Compare feature/x to itself: no changes.
	code, out, errs := runMark(t, r.dir, "list", "--base", "feature/x", "--head", "feature/x")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("empty list: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = runMark(t, r.dir, "list", "--base", "feature/x", "--head", "feature/x", "--json")
	if code != 0 {
		t.Fatalf("empty list json: code=%d errs=%q", code, errs)
	}
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Total != 0 || len(res.Files) != 0 {
		t.Fatalf("empty list json = %+v (%v)", res, err)
	}
	// clear on an empty change list is a no-op that reports no files and
	// does not create the database or a scope row.
	code, out, errs = runMark(t, r.dir, "clear", "--base", "feature/x", "--head", "feature/x")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("empty clear: code=%d out=%q errs=%q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(r.home, "diffwalk.db")); !os.IsNotExist(err) {
		t.Fatalf("read-only/empty commands created the database: %v", err)
	}
}

func TestMarkReadOnlyCommandsDoNotCreateDatabase(t *testing.T) {
	r := newMarkRepo(t)
	dbPath := filepath.Join(r.home, "diffwalk.db")
	for _, args := range [][]string{
		{"list"},
		{"list", "--json"},
		{"add", "a.txt", "--dry-run"},
		{"remove", "--all", "--dry-run"},
		{"clear", "--dry-run"},
	} {
		if code, out, errs := runMark(t, r.dir, args...); code != 0 {
			t.Fatalf("%v: code=%d out=%q stderr=%q", args, code, out, errs)
		}
		if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
			t.Fatalf("%v created the database: %v", args, err)
		}
		if entries, _ := os.ReadDir(r.home); len(entries) != 0 {
			t.Fatalf("%v wrote into DIFFWALK_HOME: %v", args, entries)
		}
	}
	// After a real write the read-only commands work against the existing DB.
	if code, _, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("add: code=%d stderr=%q", code, errs)
	}
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("add did not create the database: %v", err)
	}
	if code, out, _ := runMark(t, r.dir, "list", "--reviewed"); code != 0 || !strings.Contains(out, "reviewed  M  a.txt") {
		t.Fatalf("list --reviewed on existing db: code=%d out=%q", code, out)
	}
}

func TestMarkClearRemovesStaleMarks(t *testing.T) {
	r := newMarkRepo(t)
	// Mark a.txt reviewed, then revert it to the base content so it drops out
	// of the change list (its stored mark becomes stale and hidden).
	if code, _, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("add: code=%d stderr=%q", code, errs)
	}
	cmd := exec.Command("git", "checkout", "master", "--", "a.txt")
	cmd.Dir = r.dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("revert a.txt: %v\n%s", err, out)
	}
	// a.txt is no longer a changed file, so clear must still report and drop
	// its stored mark along with the current change-list marks.
	code, out, errs := runMark(t, r.dir, "clear", "--json")
	if code != 0 {
		t.Fatalf("clear: code=%d stderr=%q", code, errs)
	}
	var res markSetResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Count != 1 || len(res.Paths) != 1 || res.Paths[0] != "a.txt" {
		t.Fatalf("clear json = %+v (%v)", res, err)
	}
	// Restore the changed content: the old mark must not come back.
	cmd = exec.Command("git", "checkout", "feature/x", "--", "a.txt")
	cmd.Dir = r.dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("restore a.txt: %v\n%s", err, out)
	}
	code, out, _ = runMark(t, r.dir, "list", "--reviewed")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("stale mark survived clear: %q", out)
	}
}

func TestMarkSubdirPathsAndUsageOrder(t *testing.T) {
	r := newMarkRepo(t)
	sub := filepath.Join(r.dir, "pkg")
	// Locally relative path from a subdirectory resolves to pkg/x_test.go.
	code, out, errs := runMark(t, sub, "add", "x_test.go")
	if code != 0 || !strings.Contains(out, "pkg/x_test.go reviewed") {
		t.Fatalf("subdir add: code=%d out=%q stderr=%q", code, out, errs)
	}
	if code, out, _ := runMark(t, r.dir, "list", "--reviewed"); code != 0 || !strings.Contains(out, "pkg/x_test.go") {
		t.Fatalf("subdir add not persisted: %q", out)
	}
	// A "./"-prefixed path from the subdirectory resolves to the same file.
	if code, out, errs := runMark(t, sub, "remove", "./x_test.go"); code != 0 || !strings.Contains(out, "pkg/x_test.go unreviewed") {
		t.Fatalf("subdir remove: code=%d out=%q stderr=%q", code, out, errs)
	}
	// Paths are cwd-relative (like git and `ignore check`): from the
	// repository root the slash path works, from pkg/ the same spelling is
	// pkg/pkg/x_test.go and is rejected as not changed.
	if code, out, errs := runMark(t, r.dir, "add", "pkg/x_test.go"); code != 0 || !strings.Contains(out, "pkg/x_test.go reviewed") {
		t.Fatalf("root add: code=%d out=%q stderr=%q", code, out, errs)
	}
	if code, _, errs := runMark(t, sub, "remove", "pkg/x_test.go"); code != 2 {
		t.Fatalf("double-prefixed path: code=%d stderr=%q", code, errs)
	}
	// A path outside the repository is rejected with exit 2.
	if code, _, errs := runMark(t, sub, "add", "../outside.txt"); code != 2 {
		t.Fatalf("outside path: code=%d stderr=%q", code, errs)
	}
	// Usage errors win over repository/state errors: in a non-repo, a
	// missing target reports the usage error with exit 2, not exit 1.
	nonRepo := t.TempDir()
	if code, _, errs := runMark(t, nonRepo, "add"); code != 2 || !strings.Contains(errs, "need at least one") {
		t.Fatalf("missing target outside repo: code=%d stderr=%q", code, errs)
	}
}
