package ui

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

// historyTestRepo builds a small committed+modified repo and returns a model
// built against it (newModelRepo uses the shared TestMain home, so callers
// that need their own home must set DIFFWALK_HOME before calling New).
func historyTestRepo(t *testing.T) *model {
	t.Helper()
	dir := t.TempDir()
	runGit := func(args ...string) {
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
	runGit("init", "-q", "-b", "master")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "-A")
	runGit("commit", "-qm", "base")
	runGit("checkout", "-qb", "feature/x")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\nTWO\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "-A")
	runGit("commit", "-qm", "feature")
	repo := git.Open(dir)
	opts := DefaultOptions()
	opts.Base = "master"
	m, err := New(repo, "master", opts)
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 120, 30
	return &m
}

// TestHistoryPersistedAcrossRestarts: committing a tree filter writes
// history.json; a fresh model built against the same DIFFWALK_HOME restores
// it so Up browses the previous query.
func TestHistoryPersistedAcrossRestarts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	m := historyTestRepo(t)
	m2 := *m
	m2 = pressKeyMsg(m2, "/")
	m2 = pressString(m2, "a.txt")
	m2 = pressKeyMsg(m2, "enter")
	path := filepath.Join(home, "history.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("history.json not written: %v", err)
	}
	var hf historyFile
	if err := json.Unmarshal(data, &hf); err != nil {
		t.Fatalf("history.json invalid: %v\n%s", err, data)
	}
	if hf.Version != historyVersion || strings.Join(hf.Histories["tree-filter"], ",") != "a.txt" {
		t.Fatalf("history.json = %+v", hf)
	}
	// A fresh model (same home) restores the history.
	fresh := historyTestRepo(t)
	if got := fresh.hist[inputTreeFilter]; got == nil || strings.Join(got.entries, ",") != "a.txt" {
		t.Fatalf("fresh model history = %+v", got)
	}
	fresh2 := *fresh
	fresh2 = pressKeyMsg(fresh2, "/")
	fresh2 = pressKeyMsg(fresh2, "up")
	if fresh2.filter != "a.txt" {
		t.Fatalf("up after restart = %q, want a.txt", fresh2.filter)
	}
	// A second committed query persists both entries in order; the filter is
	// cleared first because "/" reopens it with the kept query text.
	m3 := m2
	m3 = pressKeyMsg(m3, "/")
	m3 = pressKeyMsg(m3, "esc")
	m3 = pressKeyMsg(m3, "/")
	m3 = pressString(m3, "b.txt")
	m3 = pressKeyMsg(m3, "enter")
	fresh3 := historyTestRepo(t)
	if got := fresh3.hist[inputTreeFilter]; got == nil || strings.Join(got.entries, ",") != "a.txt,b.txt" {
		t.Fatalf("history after second query = %+v", got)
	}
}

// TestHistoryPersistedCappedAtLimit: an oversized history.json is normalised
// to the newest histLimit entries on load, and saved files never exceed it.
func TestHistoryPersistedCappedAtLimit(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	entries := make([]string, 0, histLimit+10)
	for i := 0; i < histLimit+10; i++ {
		entries = append(entries, "q"+itoa(i))
	}
	raw, _ := json.Marshal(historyFile{Version: historyVersion, Histories: map[string][]string{"tree-filter": entries}})
	if err := os.WriteFile(filepath.Join(home, "history.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	hist, err := loadHistory()
	if err != nil {
		t.Fatalf("loadHistory: %v", err)
	}
	h := hist[inputTreeFilter]
	if h == nil || len(h.entries) != histLimit {
		t.Fatalf("loaded entries = %v, want %d", h, histLimit)
	}
	if h.entries[0] != "q10" || h.entries[len(h.entries)-1] != "q"+itoa(histLimit+9) {
		t.Fatalf("capped entries = first %q last %q", h.entries[0], h.entries[len(h.entries)-1])
	}
	if err := saveHistory(hist); err != nil {
		t.Fatalf("saveHistory: %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(home, "history.json"))
	var hf historyFile
	if err := json.Unmarshal(data, &hf); err != nil {
		t.Fatal(err)
	}
	if len(hf.Histories["tree-filter"]) != histLimit {
		t.Fatalf("saved entries = %d, want %d", len(hf.Histories["tree-filter"]), histLimit)
	}
}

// TestHistoryCorruptFileFallsBackToEmpty: a malformed or unknown-version
// history.json starts the UI normally with empty history and a startup
// notice, and does not prevent a later save from replacing it.
func TestHistoryCorruptFileFallsBackToEmpty(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	path := filepath.Join(home, "history.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := historyTestRepo(t)
	if m.historyErr == nil {
		t.Fatal("expected history load error")
	}
	if !strings.HasPrefix(m.notice, "history: ") {
		t.Fatalf("startup notice = %q, want history error", m.notice)
	}
	if len(m.hist) != 0 {
		t.Fatalf("history should be empty on corrupt file: %+v", m.hist)
	}
	// Committing a query still works and overwrites the corrupt file.
	m2 := *m
	m2 = pressKeyMsg(m2, "/")
	m2 = pressString(m2, "x")
	m2 = pressKeyMsg(m2, "enter")
	hist, err := loadHistory()
	if err != nil {
		t.Fatalf("history not replaced after commit: %v", err)
	}
	if h := hist[inputTreeFilter]; h == nil || strings.Join(h.entries, ",") != "x" {
		t.Fatalf("history after overwrite = %+v", h)
	}
	// Unknown version is also rejected rather than misread, and is never
	// overwritten by a later commit (a newer build's entries survive).
	future := []byte(`{"version":99,"histories":{"tree-filter":["a"]}}`)
	if err := os.WriteFile(path, future, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadHistory(); !errors.Is(err, errHistoryVersion) {
		t.Fatalf("unknown version err = %v, want errHistoryVersion", err)
	}
	t.Setenv("DIFFWALK_HOME", home)
	mf := historyTestRepo(t)
	if mf.historyErr == nil || mf.historyBlocked == false {
		t.Fatalf("unknown version: err=%v blocked=%v", mf.historyErr, mf.historyBlocked)
	}
	mf2 := *mf
	mf2 = pressKeyMsg(mf2, "/")
	mf2 = pressString(mf2, "new")
	mf2 = pressKeyMsg(mf2, "enter")
	got, _ := os.ReadFile(path)
	if string(got) != string(future) {
		t.Fatalf("unknown-version history.json overwritten: %s", got)
	}
}

// TestHistorySaveKeepsOtherKinds: a model that only loaded repo-filter (the
// repository picker) must not erase other kinds already in history.json.
func TestHistorySaveKeepsOtherKinds(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	path := filepath.Join(home, "history.json")
	seed := []byte(`{"version":1,"histories":{"tree-filter":["*.go"],"diff-search":["TWO"]}}`)
	if err := os.WriteFile(path, seed, 0o644); err != nil {
		t.Fatal(err)
	}
	m := NewRepoPicker(home, DefaultOptions())
	m.width, m.height = 100, 30
	if m.hist[inputTreeFilter] == nil || m.hist[inputDiffSearch] == nil {
		t.Fatalf("NewRepoPicker did not load history: %+v", m.hist)
	}
	m = pressKeyMsg(m, "/")
	m = pressString(m, "proj")
	m = pressKeyMsg(m, "enter")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var hf historyFile
	if err := json.Unmarshal(data, &hf); err != nil {
		t.Fatalf("history.json invalid: %v\n%s", err, data)
	}
	if strings.Join(hf.Histories["tree-filter"], ",") != "*.go" ||
		strings.Join(hf.Histories["diff-search"], ",") != "TWO" ||
		strings.Join(hf.Histories["repo-filter"], ",") != "proj" {
		t.Fatalf("history.json after repo-picker commit = %+v", hf.Histories)
	}
	// No stray temp files left beside history.json.
	entries, _ := os.ReadDir(home)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "history.json.tmp") {
			t.Fatalf("stale temp file left: %s", e.Name())
		}
	}
}

// TestHistoryLoadSkipsEmptyKey: an empty-string history key (e.g. a
// hand-edited file) must not populate the jump input.
func TestHistoryLoadSkipsEmptyKey(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	path := historyPath()
	if err := os.WriteFile(path, []byte(`{"version":1,"histories":{"":["x"],"unknown-kind":["y"],"tree-filter":["ok"]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	hist, err := loadHistory()
	if err != nil {
		t.Fatalf("loadHistory: %v", err)
	}
	if len(hist) != 1 || hist[inputTreeFilter] == nil || len(hist[inputTreeFilter].entries) != 1 {
		t.Fatalf("loaded = %+v, want only tree-filter", hist)
	}
	if hist[inputDiffJump] != nil || hist[inputNone] != nil {
		t.Fatalf("empty/unknown keys populated jump/none: %+v", hist)
	}
}

// TestHistorySaveFailureKeepsMemoryAndNotices: when the data directory cannot
// be written, a commit keeps the in-memory history and reports a notice.
func TestHistorySaveFailureKeepsMemoryAndNotices(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DIFFWALK_HOME", filepath.Join(blocker, "sub"))
	m := historyTestRepo(t)
	m2 := *m
	m2 = pressKeyMsg(m2, "/")
	m2 = pressString(m2, "keep")
	m2 = pressKeyMsg(m2, "enter")
	h := m2.historyBrowse(inputTreeFilter)
	if h == nil || len(h.entries) != 1 || h.entries[0] != "keep" {
		t.Fatalf("in-memory history lost on save failure: %+v", h)
	}
	if !strings.HasPrefix(m2.notice, "history: ") {
		t.Fatalf("save failure notice = %q", m2.notice)
	}
}

// TestHistoryEscAndBlankCommitDoNotWrite: Esc in an input and an Enter on a
// blank query leave history.json untouched.
func TestHistoryEscAndBlankCommitDoNotWrite(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	m := historyTestRepo(t)
	m2 := *m
	m2 = pressKeyMsg(m2, "/")
	m2 = pressString(m2, "typed-only")
	m2 = pressKeyMsg(m2, "esc")
	m2 = pressKeyMsg(m2, "/")
	m2 = pressKeyMsg(m2, "enter")
	if _, err := os.Stat(filepath.Join(home, "history.json")); !os.IsNotExist(err) {
		t.Fatalf("history.json created without a committed query: %v", err)
	}
	// A duplicate of the newest entry does not rewrite the file either.
	m3 := *m
	m3 = pressKeyMsg(m3, "/")
	m3 = pressString(m3, "q")
	m3 = pressKeyMsg(m3, "enter")
	info1, _ := os.Stat(filepath.Join(home, "history.json"))
	m4 := m3
	m4 = pressKeyMsg(m4, "/")
	m4 = pressKeyMsg(m4, "esc")
	m4 = pressKeyMsg(m4, "/")
	m4 = pressString(m4, "q")
	m4 = pressKeyMsg(m4, "enter")
	info2, _ := os.Stat(filepath.Join(home, "history.json"))
	if !info1.ModTime().Equal(info2.ModTime()) {
		t.Fatalf("duplicate commit rewrote history.json")
	}
}
