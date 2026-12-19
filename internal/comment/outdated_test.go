package comment

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

// blobsFor computes the target/base blob hashes used by ComputeOutdated.
func blobsFor(t *testing.T, repo *git.Repository, baseRev, targetRev string, files []diff.FileEntry) AnchorBlobs {
	t.Helper()
	paths := make([]string, 0, len(files))
	for i := range files {
		paths = append(paths, files[i].Path)
	}
	return AnchorBlobs{
		Target: repo.Fingerprints(targetRev, paths),
		Base:   repo.Fingerprints(baseRev, paths),
	}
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
	blobs := blobsFor(t, repo, src.Rev(), dst.Rev(), files)
	targetBlob := blobs.Target["a.txt"]
	c := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", New: 1, Quote: "one", Messages: []Message{{Seq: 1, Body: "note"}}, Blob: targetBlob}},
	}
	if o := ComputeOutdated(repo, src.Rev(), dst, files, blobs, c); len(o) != 0 {
		t.Fatalf("unchanged line should stay active: %+v", o)
	}
	// A change elsewhere in the file changes the anchored-side blob, so the
	// comment is outdated even though the anchored line's quote still matches.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\nthree\nfour\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if o := ComputeOutdated(repo, src.Rev(), dst, files, blobsFor(t, repo, src.Rev(), dst.Rev(), files), c); !o["a.txt"]["c1"] {
		t.Fatalf("changed blob should mark comment outdated: %+v", o)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("ONE changed\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if o := ComputeOutdated(repo, src.Rev(), dst, files, blobsFor(t, repo, src.Rev(), dst.Rev(), files), c); !o["a.txt"]["c1"] {
		t.Fatalf("rewritten line should be outdated: %+v", o)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("two\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if o := ComputeOutdated(repo, src.Rev(), dst, files, blobsFor(t, repo, src.Rev(), dst.Rev(), files), c); !o["a.txt"]["c1"] {
		t.Fatalf("missing line should be outdated: %+v", o)
	}
	// Restoring the original content restores the blob and the quote.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if o := ComputeOutdated(repo, src.Rev(), dst, files, blobsFor(t, repo, src.Rev(), dst.Rev(), files), c); len(o) != 0 {
		t.Fatalf("restored line should be active: %+v", o)
	}
	if o := ComputeOutdated(repo, src.Rev(), dst, nil, blobs, c); !o["a.txt"]["c1"] {
		t.Fatalf("file out of range should be outdated: %+v", o)
	}
	c["a.txt"]["c1"] = Comment{ID: "c1", New: 1, Quote: "one", Messages: []Message{{Seq: 1, Body: "note"}}}
	if o := ComputeOutdated(repo, src.Rev(), dst, files, blobsFor(t, repo, src.Rev(), dst.Rev(), files), c); !o["a.txt"]["c1"] {
		t.Fatalf("comment without blob should be outdated: %+v", o)
	}
}

func TestComputeOutdatedBlobChangedSameQuote(t *testing.T) {
	repo, dir := setupRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	files, err := repo.ListChanged(git.CompareTwoDot, src.Rev(), dst.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	before := blobsFor(t, repo, src.Rev(), dst.Rev(), files)
	blob := before.Target["a.txt"]
	c := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", New: 1, Quote: "one", Messages: []Message{{Seq: 1, Body: "note"}}, Blob: blob}},
	}
	// Inserting a line above shifts the quoted text to line 2 while line 1
	// still exists; the blob differs from the recorded one.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\none\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Reload the blob snapshot for the new content.
	files, err = repo.ListChanged(git.CompareTwoDot, src.Rev(), dst.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	after := blobsFor(t, repo, src.Rev(), dst.Rev(), files)
	if after.Target["a.txt"] == blob {
		t.Fatal("test setup: blob should have changed")
	}
	if o := ComputeOutdated(repo, src.Rev(), dst, files, after, c); !o["a.txt"]["c1"] {
		t.Fatalf("shifted comment with stale blob should be outdated: %+v", o)
	}
}

func TestComputeOutdatedDeletedLineUsesBaseSide(t *testing.T) {
	repo, dir := setupRepo(t)
	if err := os.Remove(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	files, err := repo.ListChanged(git.CompareTwoDot, src.Rev(), dst.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	blobs := blobsFor(t, repo, src.Rev(), dst.Rev(), files)
	baseBlob := blobs.Base["a.txt"]
	c := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", Old: 1, Quote: "one", Messages: []Message{{Seq: 1, Body: "why delete"}}, Blob: baseBlob}},
	}
	if o := ComputeOutdated(repo, src.Rev(), dst, files, blobs, c); len(o) != 0 {
		t.Fatalf("unchanged deleted line should be active: %+v", o)
	}
	c["a.txt"]["c1"] = Comment{ID: "c1", Old: 1, Quote: "different", Messages: []Message{{Seq: 1, Body: "why delete"}}, Blob: baseBlob}
	if o := ComputeOutdated(repo, src.Rev(), dst, files, blobs, c); !o["a.txt"]["c1"] {
		t.Fatalf("changed source line should be outdated: %+v", o)
	}
	_ = diff.FileEntry{}
}

func TestComputeOutdatedOldSideUsesMergeBaseInThreeDot(t *testing.T) {
	repo, dir := setupRepo(t)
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
		return strings.TrimSpace(string(out))
	}
	// Feature branch deletes a.txt; master later changes it to another line.
	run("checkout", "-qb", "feature")
	if err := os.Remove(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "delete a")
	run("checkout", "-q", "master")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("master change\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "change a on master")
	run("checkout", "-q", "feature")
	src, dst := git.Ref{Branch: "master"}, git.Ref{Branch: "feature"}
	mb, err := repo.MergeBase(src.Rev(), dst.Rev())
	if err != nil {
		t.Fatal(err)
	}
	files, err := repo.ListChanged(git.CompareThreeDot, src.Rev(), dst.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	blobs := blobsFor(t, repo, mb, dst.Rev(), files)
	c := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", Old: 1, Quote: "one", Messages: []Message{{Seq: 1, Body: "why delete"}}, Blob: blobs.Base["a.txt"]}},
	}
	// With the merge-base as baseline the deleted line is still "one".
	if o := ComputeOutdated(repo, mb, dst, files, blobs, c); len(o) != 0 {
		t.Fatalf("old-side comment should match the merge-base content: %+v", o)
	}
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
