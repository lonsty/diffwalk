package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

// newDebugRepo creates a temporary repository with a master branch, a feature
// branch and a change set that includes a modified file, a rename and a
// low-attention lock file.
func newDebugRepo(t *testing.T) string {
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
	os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "docs/old.md"), []byte("doc\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\nTWO\nthree\n"), 0o644)
	run("mv", "docs/old.md", "docs/new.md")
	os.WriteFile(filepath.Join(dir, "yarn.lock"), []byte("lock\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "feature")
	return dir
}

func runDebugIn(dir string, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := runDebugDiff(args, &out, &errb,
		func() (string, error) { return dir, nil },
		func() (*git.Repository, error) { return git.Open(dir), nil },
	)
	return code, out.String(), errb.String()
}

func TestDebugDiffRepoOutput(t *testing.T) {
	dir := newDebugRepo(t)
	// Isolate ignore config so the built-in low-attention defaults apply.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	code, out, errs := runDebugIn(dir)
	if code != 0 {
		t.Fatalf("debug-diff: code=%d stderr=%q", code, errs)
	}
	for _, want := range []string{
		"repo root : " + dir,
		"compare   : two-dot",
		"merge-base: ",
		"base      : ",
		"head      : ",
		"git diff  :",
		"ignore    : ",
		"files     : 3 (1 low-attention)",
		"  h A yarn.lock +1 -0",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("debug-diff output missing %q:\n%s", want, out)
		}
	}
	// The rename shows its old path.
	if !strings.Contains(out, "R docs/new.md <- docs/old.md") {
		t.Fatalf("rename line missing:\n%s", out)
	}
	if !strings.Contains(out, "M a.txt +2 -1") {
		t.Fatalf("modified line missing:\n%s", out)
	}
}

func TestDebugDiffCompareModesAndErrors(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	code, out, errs := runDebugIn(dir, "--compare", "three-dot")
	if code != 0 || !strings.Contains(out, "compare   : three-dot") {
		t.Fatalf("three-dot: code=%d out=%q errs=%q", code, out, errs)
	}
	// Unknown compare mode: exit 1 on stderr, stdout keeps the structural
	// header absent.
	code, out, errs = runDebugIn(dir, "--compare", "bogus")
	if code != 1 || !strings.Contains(errs, "unknown compare mode") {
		t.Fatalf("bogus compare: code=%d errs=%q", code, errs)
	}
	if strings.Contains(out, "unknown compare mode") {
		t.Fatalf("compare error must not go to stdout: %q", out)
	}
	// Missing base ref: listChanged fails, exit 1, error on stderr.
	code, out, errs = runDebugIn(dir, "nosuchref")
	if code != 1 || !strings.Contains(errs, "diffwalk:") {
		t.Fatalf("missing base: code=%d out=%q errs=%q", code, out, errs)
	}
	if !strings.Contains(out, "listChanged: error:") {
		t.Fatalf("missing base stdout should show the listChanged error line:\n%s", out)
	}
	// Missing --compare value.
	code, _, errs = runDebugIn(dir, "--compare")
	if code != 1 || !strings.Contains(errs, "unknown compare mode") && !strings.Contains(errs, "needs a mode") {
		t.Fatalf("--compare without mode: code=%d errs=%q", code, errs)
	}
}

func TestDebugDiffOutsideRepo(t *testing.T) {
	dir := t.TempDir()
	var out, errb bytes.Buffer
	code := runDebugDiff(nil, &out, &errb,
		func() (string, error) { return dir, nil },
		func() (*git.Repository, error) { return nil, os.ErrNotExist },
	)
	if code != 0 {
		t.Fatalf("outside repo: code=%d stderr=%q", code, errb.String())
	}
	if !strings.Contains(out.String(), "repo root : (none — "+dir+" is not a git work tree)") || !strings.Contains(out.String(), "repos     : 0") {
		t.Fatalf("outside repo output = %q", out.String())
	}
	// getwd failure returns 1 and writes the error.
	var errb2 bytes.Buffer
	code = runDebugDiff(nil, &out, &errb2,
		func() (string, error) { return "", os.ErrPermission },
		func() (*git.Repository, error) { return nil, os.ErrNotExist },
	)
	if code != 1 || !strings.Contains(errb2.String(), "permission denied") {
		t.Fatalf("getwd failure: code=%d stderr=%q", code, errb2.String())
	}
}

func TestDebugDiffEnvAndExplicitBase(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// DIFFWALK_BASE is used when no positional base is given.
	t.Setenv("DIFFWALK_BASE", "master")
	code, out, errs := runDebugIn(dir)
	if code != 0 || !strings.Contains(out, "base      : master") {
		t.Fatalf("DIFFWALK_BASE: code=%d errs=%q out=%q", code, errs, out)
	}
	// An explicit positional base overrides it: compare an older commit.
	cmd := exec.Command("git", "rev-parse", "master~0")
	cmd.Dir = dir
	revOut, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	rev := strings.TrimSpace(string(revOut))
	code, out, errs = runDebugIn(dir, rev)
	if code != 0 || !strings.Contains(out, "base      : "+rev) {
		t.Fatalf("explicit base: code=%d errs=%q out=%q", code, errs, out)
	}
}
