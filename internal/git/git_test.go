package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// testRepo creates a temporary repository and returns its Repository handle
// plus a helper to run git inside it.
type testRepo struct {
	*Repository
	t   *testing.T
	dir string
}

func newTestRepo(t *testing.T) *testRepo {
	t.Helper()
	dir := t.TempDir()
	tr := &testRepo{t: t, dir: dir}
	tr.git("init", "-q")
	tr.git("config", "user.email", "t@t")
	tr.git("config", "user.name", "t")
	tr.Repository = &Repository{Dir: dir}
	tr.loadRemotes()
	return tr
}

func (tr *testRepo) git(args ...string) string {
	tr.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = tr.dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.quotepath", "GIT_CONFIG_VALUE_0=false")
	out, err := cmd.CombinedOutput()
	if err != nil {
		tr.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func (tr *testRepo) write(name, body string) {
	tr.t.Helper()
	full := filepath.Join(tr.dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		tr.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		tr.t.Fatal(err)
	}
}

func (tr *testRepo) commit(msg string) {
	tr.t.Helper()
	tr.git("add", "-A")
	tr.git("commit", "-qm", msg)
}

func findEntry(files []diff.FileEntry, path string) *diff.FileEntry {
	for i := range files {
		if files[i].Path == path {
			return &files[i]
		}
	}
	return nil
}

func TestDiffRange(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n")
	tr.commit("one")
	tr.git("checkout", "-qb", "feat")
	tr.write("a.txt", "two\n")
	tr.commit("two")
	tr.git("checkout", "-q", "master")

	rng, err := tr.DiffRange("feat", "master")
	if err != nil {
		t.Fatal(err)
	}
	if len(rng) != 2 || rng[1] != "master" {
		t.Fatalf("DiffRange(feat, master) = %v, want [<base> master]", rng)
	}

	rng, err = tr.DiffRange("feat", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rng) != 1 {
		t.Fatalf("DiffRange(feat, '') = %v, want one revision", rng)
	}

	rng, err = tr.DiffRange("", "")
	if err != nil || len(rng) != 1 || rng[0] != "HEAD" {
		t.Fatalf("DiffRange('', '') = %v, %v; want [HEAD]", rng, err)
	}
}

func TestListChangedCrossRefStatus(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("keep.txt", "keep\n")
	tr.write("gone.txt", "gone\n")
	tr.commit("one")
	tr.git("checkout", "-qb", "feat")
	tr.git("rm", "-q", "gone.txt")
	tr.write("new.txt", "new\n")
	tr.commit("two")
	tr.write("untracked.txt", "u\n")

	// Comparing two refs: the deleted file still exists in the working tree
	// (checked out on feat), but must be reported as D, not M.
	files, err := tr.ListChanged("master", "feat")
	if err != nil {
		t.Fatal(err)
	}
	if e := findEntry(files, "gone.txt"); e == nil || e.Status != diff.Deleted {
		t.Fatalf("gone.txt = %+v, want Deleted", e)
	}
	if e := findEntry(files, "new.txt"); e == nil || e.Status != diff.Added {
		t.Fatalf("new.txt = %+v, want Added", e)
	}
	if e := findEntry(files, "untracked.txt"); e != nil {
		t.Fatalf("untracked file must not appear when comparing two refs: %+v", e)
	}

	// Target is the working tree: untracked files are included.
	files, err = tr.ListChanged("master", "")
	if err != nil {
		t.Fatal(err)
	}
	if e := findEntry(files, "untracked.txt"); e == nil || e.Status != diff.Added {
		t.Fatalf("untracked.txt = %+v, want Added", e)
	}
}

func TestListChangedRenamed(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("old.txt", "same content\n")
	tr.commit("one")
	tr.git("mv", "old.txt", "new.txt")
	tr.commit("rename")

	files, err := tr.ListChanged("HEAD~1", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("got %d entries, want 1: %+v", len(files), files)
	}
	e := files[0]
	if e.Path != "new.txt" || e.OldPath != "old.txt" || e.Status != diff.Renamed {
		t.Fatalf("entry = %+v, want R old.txt -> new.txt", e)
	}
}

func TestListChangedSpecialPathsAndBinary(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("中文.md", "a\n")
	tr.write("a\tb.txt", "1\n")
	tr.write("image.bin", "\x00\x01\x02\x03")
	tr.commit("one")

	tr.write("中文.md", "b\n")
	tr.write("a\tb.txt", "2\n")
	tr.write("image.bin", "\x00\x01\x02\x04")
	tr.commit("two")

	files, err := tr.ListChanged("HEAD~1", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"中文.md", "a\tb.txt", "image.bin"} {
		if e := findEntry(files, p); e == nil {
			t.Fatalf("missing %q in %+v", p, files)
		}
	}
	if e := findEntry(files, "image.bin"); e == nil || !e.IsBinary {
		t.Fatalf("image.bin = %+v, want binary", e)
	}
}

func TestFileDiffRenamedAndUntracked(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("old.txt", "one\ntwo\n")
	tr.commit("one")
	tr.git("mv", "old.txt", "new.txt")
	tr.write("new.txt", "one\nTWO\n")
	tr.write("fresh.txt", "fresh\n")

	out, err := tr.FileDiff("master", "", "new.txt", "old.txt", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "new.txt") && !strings.Contains(out, "old.txt") {
		t.Fatalf("rename diff unexpected:\n%s", out)
	}
	if !strings.Contains(out, "-two") || !strings.Contains(out, "+TWO") {
		t.Fatalf("rename diff should show the content change:\n%s", out)
	}

	out, err = tr.FileDiff("master", "", "fresh.txt", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "+fresh") {
		t.Fatalf("untracked diff unexpected:\n%s", out)
	}
}

func TestMergeBaseUnrelatedHistories(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a", "1\n")
	tr.commit("one")
	tr.git("checkout", "--orphan", "other")
	tr.git("rm", "-rf", ".")
	tr.write("b", "2\n")
	tr.commit("two")
	tr.git("checkout", "-q", "master")

	rng, err := tr.DiffRange("master", "other")
	if err != nil {
		t.Fatal(err)
	}
	if len(rng) != 2 {
		t.Fatalf("DiffRange on unrelated histories = %v", rng)
	}
}

func TestFingerprint(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n")
	tr.commit("one")
	commitFP := tr.Fingerprint("HEAD", "a.txt")
	wtFP := tr.Fingerprint("", "a.txt")
	if commitFP == "" || commitFP != wtFP {
		t.Fatalf("fingerprints should match for unchanged file: commit=%q wt=%q", commitFP, wtFP)
	}
	tr.write("a.txt", "two\n")
	if wtFP2 := tr.Fingerprint("", "a.txt"); wtFP2 == wtFP {
		t.Fatalf("fingerprint did not change after edit")
	}
	if got := tr.Fingerprint("HEAD", "missing.txt"); got != "missing" {
		t.Fatalf("missing fingerprint = %q", got)
	}
}
