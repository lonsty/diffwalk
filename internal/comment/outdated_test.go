package comment

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

func setupRepo(t *testing.T) (*git.Repository, string) {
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
	run("init", "-q")
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "one\n")
	write("b.txt", "two\n")
	run("add", "-A")
	run("commit", "-qm", "one")
	return git.Open(dir), dir
}

func TestComputeOutdated(t *testing.T) {
	repo, dir := setupRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	files, err := repo.ListChanged(git.CompareTwoDot, src.Rev(), dst.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	c := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", New: 1, Quote: "one", Text: "note"}},
	}
	if o := ComputeOutdated(repo, src, dst, files, c); len(o) != 0 {
		t.Fatalf("unchanged line should stay active: %+v", o)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("ONE changed\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if o := ComputeOutdated(repo, src, dst, files, c); !o["a.txt"]["c1"] {
		t.Fatalf("rewritten line should be outdated: %+v", o)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("two\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if o := ComputeOutdated(repo, src, dst, files, c); !o["a.txt"]["c1"] {
		t.Fatalf("missing line should be outdated: %+v", o)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if o := ComputeOutdated(repo, src, dst, files, c); len(o) != 0 {
		t.Fatalf("restored line should be active: %+v", o)
	}
	if o := ComputeOutdated(repo, src, dst, nil, c); !o["a.txt"]["c1"] {
		t.Fatalf("file out of range should be outdated: %+v", o)
	}
}

func TestComputeOutdatedDeletedLineUsesSourceSide(t *testing.T) {
	repo, dir := setupRepo(t)
	if err := os.Remove(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	files, err := repo.ListChanged(git.CompareTwoDot, src.Rev(), dst.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	c := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", Old: 1, Quote: "one", Text: "why delete"}},
	}
	if o := ComputeOutdated(repo, src, dst, files, c); len(o) != 0 {
		t.Fatalf("unchanged deleted line should be active: %+v", o)
	}
	c["a.txt"]["c1"] = Comment{ID: "c1", Old: 1, Quote: "different", Text: "why delete"}
	if o := ComputeOutdated(repo, src, dst, files, c); !o["a.txt"]["c1"] {
		t.Fatalf("changed source line should be outdated: %+v", o)
	}
	_ = diff.FileEntry{}
}

func TestNewlyOutdated(t *testing.T) {
	prev := map[string]map[string]bool{}
	next := map[string]map[string]bool{"a.txt": {"c1": true, "c2": true, "c3": true}}
	comments := map[string]map[string]Comment{"a.txt": {
		"c1": {ID: "c1"},
		"c2": {ID: "c2", Resolved: true},
		"c3": {ID: "c3"},
	}}
	if n := NewlyOutdated(prev, next, comments); n != 2 {
		t.Fatalf("NewlyOutdated = %d, want 2", n)
	}
	if n := NewlyOutdated(next, next, comments); n != 0 {
		t.Fatalf("NewlyOutdated repeated = %d, want 0", n)
	}
}
