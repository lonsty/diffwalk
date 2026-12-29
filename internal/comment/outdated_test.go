package comment

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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

// blobsFor computes the head/base blob hashes used by ComputeOutdated.
func blobsFor(t *testing.T, repo *git.Repository, baseRev, headRev string, files []diff.FileEntry) AnchorBlobs {
	t.Helper()
	paths := make([]string, 0, len(files))
	for i := range files {
		paths = append(paths, files[i].Path)
	}
	return AnchorBlobs{
		Head: repo.Fingerprints(headRev, paths),
		Base: repo.Fingerprints(baseRev, paths),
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
	headBlob := blobs.Head["a.txt"]
	c := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", New: 1, Quote: "one", Messages: []Message{{Seq: 1, Body: "note"}}, Blob: headBlob}},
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
	blob := before.Head["a.txt"]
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
	if after.Head["a.txt"] == blob {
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
		t.Fatalf("changed base line should be outdated: %+v", o)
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

func TestComputeOutdatedBatchesFileReads(t *testing.T) {
	repo, dir := setupRepo(t)
	// Many files changed on the head side, all with comments anchored.
	const n = 12
	for i := 0; i < n; i++ {
		name := "f" + strconv.Itoa(i) + ".txt"
		if err := os.WriteFile(filepath.Join(dir, name), []byte("line one\nline two\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	files, err := repo.ListChanged(git.CompareTwoDot, src.Rev(), dst.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	blobs := blobsFor(t, repo, src.Rev(), dst.Rev(), files)
	comments := map[string]map[string]Comment{}
	for i := 0; i < n; i++ {
		name := "f" + strconv.Itoa(i) + ".txt"
		comments[name] = map[string]Comment{
			"c" + strconv.Itoa(i): {ID: "c" + strconv.Itoa(i), New: 2, Quote: "line two", Messages: []Message{{Seq: 1, Body: "n"}}, Blob: blobs.Head[name]},
		}
	}
	calls := 0
	repo.OnCommand = func(args []string) { calls++ }
	out := ComputeOutdated(repo, src.Rev(), dst, files, blobs, comments)
	repo.OnCommand = nil
	if len(out) != 0 {
		t.Fatalf("expected no outdated comments, got %+v", out)
	}
	if calls > 2 {
		t.Fatalf("ComputeOutdated started %d git processes for %d worktree files, want <= 2", calls, n)
	}
	// One file's line text changes: only that comment becomes outdated, the
	// batch path still proves the quote mismatch.
	if err := os.WriteFile(filepath.Join(dir, "f3.txt"), []byte("line one\nCHANGED\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	blobs2 := blobsFor(t, repo, src.Rev(), dst.Rev(), files)
	// Blob changed first, so the blob check flags it; adjust the comment blob
	// to the new blob and make sure the quote mismatch alone flags it too.
	c := comments["f3.txt"]["c3"]
	c.Blob = blobs2.Head["f3.txt"]
	comments["f3.txt"]["c3"] = c
	out = ComputeOutdated(repo, src.Rev(), dst, files, blobs2, comments)
	if !out["f3.txt"]["c3"] {
		t.Fatalf("changed quote should make comment outdated: %+v", out)
	}
	if len(out) != 1 {
		t.Fatalf("only f3 should be outdated: %+v", out)
	}
}

func TestComputeOutdatedBatchSemanticsEmptyMissingCRLF(t *testing.T) {
	repo, dir := setupRepo(t)
	// Head side (committed) files: crlf, no trailing newline, empty, missing.
	head := git.Ref{Branch: "HEAD"}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("crlf.txt", "one\r\ntwo\r\n")
	write("nonl.txt", "one\ntwo")
	write("empty.txt", "")
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("add", "-A")
	run("commit", "-qm", "two")
	base, err := repo.Out("rev-parse", "HEAD~1")
	if err != nil {
		t.Fatal(err)
	}
	// Anchor against HEAD (base=HEAD~1, head=HEAD) with comments on files
	// present at HEAD~1 but changed at HEAD.
	files, err := repo.ListChanged(git.CompareTwoDot, base, head.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	blobs := blobsFor(t, repo, base, head.Rev(), files)
	quotes := map[string]string{
		"crlf.txt": "two", // CRLF stripped: line 2 is "two"
		"nonl.txt": "two", // no trailing newline still has line 2
	}
	comments := map[string]map[string]Comment{}
	for path, quote := range quotes {
		comments[path] = map[string]Comment{path: {ID: path, New: 2, Quote: quote, Messages: []Message{{Seq: 1, Body: "n"}}, Blob: blobs.Head[path]}}
	}
	if o := ComputeOutdated(repo, base, head, files, blobs, comments); len(o) != 0 {
		t.Fatalf("unchanged quotes should stay active: %+v", o)
	}
	// Empty file has zero lines: a comment on line 1 is outdated.
	comments["empty.txt"] = map[string]Comment{
		"e1": {ID: "e1", New: 1, Quote: "", Messages: []Message{{Seq: 1, Body: "n"}}, Blob: blobs.Head["empty.txt"]},
	}
	if o := ComputeOutdated(repo, base, head, files, blobs, comments); !o["empty.txt"]["e1"] {
		t.Fatalf("comment on empty file should be outdated: %+v", o)
	}
	delete(comments, "empty.txt")
	// Comment on a file no longer in the change set is outdated.
	comments["gone.txt"] = map[string]Comment{
		"g1": {ID: "g1", New: 1, Quote: "x", Messages: []Message{{Seq: 1, Body: "n"}}, Blob: "x"},
	}
	if o := ComputeOutdated(repo, base, head, files, blobs, comments); !o["gone.txt"]["g1"] {
		t.Fatalf("comment on out-of-range file should be outdated: %+v", o)
	}
}
