package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func mkdirAll(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mkRepo(t *testing.T, dir string) {
	t.Helper()
	mkdirAll(t, dir)
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init %s: %v\n%s", dir, err, out)
	}
}

func TestDiscoverReposDepthsAndSkips(t *testing.T) {
	root := t.TempDir()
	mkRepo(t, filepath.Join(root, "r1"))                   // depth 1
	mkRepo(t, filepath.Join(root, "g1", "r2"))             // depth 2
	mkRepo(t, filepath.Join(root, "g1", "s1", "r3"))       // depth 3 (max)
	mkRepo(t, filepath.Join(root, "g1", "s1", "t1", "r4")) // depth 4, excluded
	mkRepo(t, filepath.Join(root, ".hidden", "rh"))        // hidden
	mkRepo(t, filepath.Join(root, "node_modules", "rn"))   // ignored dep dir
	mkRepo(t, filepath.Join(root, "g2", "outer"))          // nested repos
	mkRepo(t, filepath.Join(root, "g2", "outer", "inner"))

	// A .git file (worktree-style) is also recognised.
	wt := filepath.Join(root, "g3", "wt")
	mkdirAll(t, wt)
	writeFile(t, filepath.Join(wt, ".git"), "gitdir: /nonexistent\n")

	// Unreadable directory must not abort the scan. Permissions do not apply
	// to root, so the check is skipped there.
	if os.Geteuid() != 0 {
		unreadable := filepath.Join(root, "noperm")
		mkRepo(t, filepath.Join(unreadable, "inside"))
		if err := os.Chmod(unreadable, 0o000); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(unreadable, 0o755)
	}

	got := DiscoverRepos(root)
	var rels []string
	for _, r := range got {
		rels = append(rels, r.Rel)
	}
	want := []string{"g1/r2", "g1/s1/r3", "g2/outer", "g3/wt", "r1"}
	if !reflect.DeepEqual(rels, want) {
		t.Fatalf("DiscoverRepos = %v, want %v", rels, want)
	}
	for _, r := range got {
		if !filepath.IsAbs(r.Path) {
			t.Errorf("Path %q is not absolute", r.Path)
		}
	}
}

func TestDiscoverReposRelativeRootAndError(t *testing.T) {
	root := t.TempDir()
	mkRepo(t, filepath.Join(root, "g", "r1"))
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)
	got := DiscoverRepos(".")
	if len(got) != 1 {
		t.Fatalf("DiscoverRepos(.) = %+v", got)
	}
	if !filepath.IsAbs(got[0].Path) {
		t.Fatalf("Path %q is not absolute for relative root", got[0].Path)
	}
	if _, err := DiscoverReposErr(filepath.Join(root, "does-not-exist")); err == nil {
		t.Fatalf("DiscoverReposErr on missing root should fail")
	}
}

// statusRepo creates a committed temp repository and returns dir plus helpers.
func statusRepo(t *testing.T) (string, func(...string) string) {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	run("init", "-q")
	run("config", "user.email", "t@t")
	run("config", "user.name", "t")
	writeFile(t, filepath.Join(dir, "a.txt"), "one\n")
	run("add", "-A")
	run("commit", "-qm", "one")
	return dir, run
}

func TestStatusSummaryStates(t *testing.T) {
	// Clean repository.
	dir, run := statusRepo(t)
	st := StatusSummary(dir)
	if st.Branch == "" || st.Detached || st.Empty || !st.Clean() {
		t.Fatalf("clean status = %+v", st)
	}
	if st.Ahead != 0 || st.Behind != 0 {
		t.Fatalf("clean ahead/behind = %+v", st)
	}

	// Modified + untracked.
	writeFile(t, filepath.Join(dir, "a.txt"), "changed\n")
	writeFile(t, filepath.Join(dir, "new.txt"), "new\n")
	st = StatusSummary(dir)
	if st.Modified != 1 || st.Untracked != 1 || st.Staged != 0 {
		t.Fatalf("modified/untracked status = %+v", st)
	}

	// Staged change.
	run("add", "new.txt")
	st = StatusSummary(dir)
	if st.Staged != 1 || st.Untracked != 0 {
		t.Fatalf("staged status = %+v", st)
	}

	// Empty repository.
	empty := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = empty
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("init empty: %v\n%s", err, out)
	}
	st = StatusSummary(empty)
	if !st.Empty {
		t.Fatalf("empty repo status = %+v, want Empty", st)
	}
}

func TestStatusSummaryAheadBehindAndDetached(t *testing.T) {
	// Bare origin + two clones to produce a diverged branch: local is +2 ahead
	// and 1 behind origin/master.
	bare := t.TempDir()
	runGit := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s %v: %v\n%s", dir, args, err, out)
		}
		return string(out)
	}
	runGit(bare, "init", "-q", "--bare")

	seed := t.TempDir()
	runGit(seed, "init", "-q", "--initial-branch=master")
	runGit(seed, "config", "user.email", "t@t")
	runGit(seed, "config", "user.name", "t")
	writeFile(t, filepath.Join(seed, "f.txt"), "one\n")
	runGit(seed, "add", "-A")
	runGit(seed, "commit", "-qm", "one")
	runGit(seed, "remote", "add", "origin", bare)
	runGit(seed, "push", "-q", "-u", "origin", "master")

	// Another clone pushes one commit so the seed needs to fetch a behind.
	other := t.TempDir()
	runGit(other, "clone", "-q", bare, ".")
	runGit(other, "config", "user.email", "t@t")
	runGit(other, "config", "user.name", "t")
	writeFile(t, filepath.Join(other, "f.txt"), "other\n")
	runGit(other, "commit", "-qam", "other")
	runGit(other, "push", "-q")

	// Seed: two local commits, then fetch the remote one -> ahead 2, behind 1.
	writeFile(t, filepath.Join(seed, "f.txt"), "two\n")
	runGit(seed, "commit", "-qam", "two")
	writeFile(t, filepath.Join(seed, "f.txt"), "three\n")
	runGit(seed, "commit", "-qam", "three")
	runGit(seed, "fetch", "-q")

	st := StatusSummary(seed)
	if st.Ahead != 2 || st.Behind != 1 {
		t.Fatalf("ahead/behind = +%d -%d, want +2 -1 (status %+v)", st.Ahead, st.Behind, st)
	}

	// Detached HEAD reports Detached and a short hash.
	runGit(seed, "checkout", "-q", "--detach", "HEAD")
	st = StatusSummary(seed)
	if !st.Detached || st.DetachedShort == "" {
		t.Fatalf("detached status = %+v", st)
	}
}
