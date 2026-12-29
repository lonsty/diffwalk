package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func TestScanReposParallelStatusOrderAndError(t *testing.T) {
	root := t.TempDir()
	mkRepo := func(rel string) {
		t.Helper()
		dir := filepath.Join(root, rel)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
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
		run("config", "user.email", "t@t")
		run("config", "user.name", "h")
		if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		run("add", "-A")
		run("commit", "-qm", "one")
	}
	for _, rel := range []string{"a/one", "b/two", "c/three", "d/four", "e/five"} {
		mkRepo(rel)
	}
	// A directory that looks like a repository to discovery but fails git status.
	bad := filepath.Join(root, "f", "bad")
	if err := os.MkdirAll(filepath.Join(bad, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	infos, err := git.DiscoverReposErr(root)
	if err != nil {
		t.Fatal(err)
	}
	msg, ok := scanRepos(root, 7)().(reposScannedMsg)
	if !ok {
		t.Fatalf("scanRepos did not return reposScannedMsg")
	}
	if msg.gen != 7 || msg.err != nil {
		t.Fatalf("msg gen=%d err=%v", msg.gen, msg.err)
	}
	if len(msg.entries) != len(infos) {
		t.Fatalf("entries=%d want %d", len(msg.entries), len(infos))
	}
	for i, info := range infos {
		if msg.entries[i].Info.Path != info.Path {
			t.Fatalf("entry %d path=%q want %q", i, msg.entries[i].Info.Path, info.Path)
		}
		want := git.StatusSummary(info.Path)
		got := msg.entries[i].Status
		if info.Path == bad {
			if !got.Err {
				t.Fatalf("bad repo status = %+v, want Err", got)
			}
			continue
		}
		if got != want {
			t.Fatalf("entry %d status=%+v want %+v", i, got, want)
		}
	}
}
