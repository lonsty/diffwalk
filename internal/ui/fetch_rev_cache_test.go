package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	git "github.com/lonsty/diffwalk/internal/git"
)

// TestApplyFetchReusesQuickPickRevResolutions counts git rev-parse calls during
// a successful fetch apply: the after-fetch base/head comparison reuses the
// resolutions the quick pick refresh made instead of resolving them again.
func TestApplyFetchReusesQuickPickRevResolutions(t *testing.T) {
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
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "one")
	run("checkout", "-qb", "feature/x")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "two")

	repo := git.Open(dir)
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.fetchGen = 1
	m.fetching = true

	var revParses []string
	repo.OnCommand = func(args []string) {
		if len(args) > 0 && args[0] == "rev-parse" {
			revParses = append(revParses, strings.Join(args, " "))
		}
	}
	nm, _ := m.Update(fetchMsg{gen: 1})
	m = nm.(model)
	repo.OnCommand = nil
	if m.fetchErr != "" {
		t.Fatalf("fetchErr = %q", m.fetchErr)
	}
	// The after-fetch comparison must not resolve base/head a second time
	// beyond the one resolution made inside the quick pick refresh.
	counts := map[string]int{}
	for _, c := range revParses {
		counts[strings.TrimPrefix(c, "rev-parse --verify ")]++
	}
	for rev, n := range counts {
		if n > 2 { // before-fetch canonicalRev + one shared resolution
			t.Fatalf("rev %q resolved %d times: %v", rev, n, revParses)
		}
	}
}

// TestRefreshQuickPicksWithCacheReturnsResolvedRevs checks the returned cache
// holds the resolved base/head revs so applyFetch can compare without another
// rev-parse.
func TestRefreshQuickPicksWithCacheReturnsResolvedRevs(t *testing.T) {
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
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "one")
	repo := git.Open(dir)
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	// Use a branch-tracked base (no pinned commit) like after a fetch moves it.
	m.base = git.Ref{Branch: "master"}
	cache := m.refreshQuickPicksWithCache()
	if cache == nil {
		t.Fatal("nil cache")
	}
	full, err := repo.Out("rev-parse", "--verify", "master")
	if err != nil {
		t.Fatal(err)
	}
	if cache["master"] != full {
		t.Fatalf("cache[master] = %q, want %q", cache["master"], full)
	}
}
