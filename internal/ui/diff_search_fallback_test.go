package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// fallbackRepo builds a repository with two branches: master holds a.txt with
// a marker far from the changed line, feature changes line 1 only. The diff of
// master..feature therefore shows a hunk that does not contain the marker,
// while the head-side whole file does.
func fallbackRepo(t *testing.T) (*git.Repository, model) {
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
	write := func(name, body string) {
		t.Helper()
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "master")
	var body strings.Builder
	body.WriteString("first line\n")
	for i := 0; i < 20; i++ {
		body.WriteString("filler line\n")
	}
	body.WriteString("UNIQUE_MARKER here\n")
	body.WriteString("last line\n")
	write("a.txt", body.String())
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature")
	base := body.String()
	write("a.txt", strings.Replace(base, "first line", "first line changed", 1))
	run("commit", "-qam", "change first line")

	repo := git.Open(dir)
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.SetHead("feature")
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	return repo, m
}

// openDiffPath opens the diff page on the tree row for path.
func openDiffPath(t *testing.T, m model, path string) model {
	t.Helper()
	found := false
	for i, r := range m.rows {
		if !r.Node.IsDir && r.Node.Path == path {
			m.cursor = i
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("row for %q not found in tree", path)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff || m.diffPath != path || len(m.diffLines) == 0 {
		t.Fatalf("open %q: cur=%v path=%q lines=%d", path, m.cur, m.diffPath, len(m.diffLines))
	}
	return m
}

// startSearch enters the diff search input and types query, running the
// fallback fetch command the initial keystrokes schedule. It stops before
// Enter so the test can decide what Enter should do.
func startSearch(t *testing.T, m model, query string) model {
	t.Helper()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	var fetch tea.Cmd
	for _, r := range query {
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
		if cmd != nil {
			fetch = cmd
		}
	}
	if fetch == nil {
		t.Fatal("typing a query with no diff match should schedule a whole-file read")
	}
	m = runCmd(m, fetch)
	return m
}

func TestDiffSearchFallbackShowsWholeFileHitAndEnterSwitches(t *testing.T) {
	repo, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	if len(m.searchHits) != 0 {
		t.Fatalf("setup: expected no initial search hits")
	}
	if strings.Contains(strings.Join(m.diffPlain, "\n"), "UNIQUE_MARKER") {
		t.Fatal("setup: marker should not be in the changed-hunks diff")
	}
	shows := 0
	repo.OnCommand = func(args []string) {
		if len(args) > 0 && args[0] == "show" {
			shows++
		}
	}
	m = startSearch(t, m, "UNIQUE_MARKER")
	repo.OnCommand = nil
	if shows != 1 {
		t.Fatalf("whole-file read started %d git show processes, want 1", shows)
	}
	if len(m.searchHits) != 0 {
		t.Fatalf("diff hits = %v, want none", m.searchHits)
	}
	if m.fileHits != 1 || !m.searchFallbackAvailable() {
		t.Fatalf("fileHits=%d fallback=%v, want 1/true", m.fileHits, m.searchFallbackAvailable())
	}
	tail := stripANSI(m.pageSpec().Tail(m))
	if !strings.Contains(tail, "/UNIQUE_MARKER  no match in diff · 1 line in file") {
		t.Fatalf("tail = %q, want whole-file fallback reading", tail)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "whole file") {
		t.Fatalf("search hint = %q, want ⏎ whole file", hint)
	}
	if m.searchMode && !strings.Contains(stripANSI(m.pageSpec().Badge(m)), "search") {
		t.Fatalf("badge = %q", m.pageSpec().Badge(m))
	}

	// Enter keeps the query, switches to the whole-file view, reloads and
	// lands on the marker match.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.searchMode {
		t.Fatal("Enter must leave the search input")
	}
	if !m.diffFull {
		t.Fatal("Enter with a whole-file hit must switch to the whole-file view")
	}
	if m.notice != "no match in diff · showing whole file" {
		t.Fatalf("notice = %q", m.notice)
	}
	if cmd == nil {
		t.Fatal("Enter fallback must reload the file in whole-file view")
	}
	m = runCmd(m, cmd)
	full := strings.Join(m.diffPlain, "\n")
	if !strings.Contains(full, "UNIQUE_MARKER") {
		t.Fatalf("whole-file view missing the marker line:\n%s", full)
	}
	if len(m.searchHits) == 0 {
		t.Fatal("whole-file view should match the kept query")
	}
	if m.diffCur < 0 || m.diffCur >= len(m.diffPlain) || !strings.Contains(m.diffPlain[m.diffCur], "UNIQUE_MARKER") {
		t.Fatalf("cursor = %d (%q), want the marker line", m.diffCur, m.diffPlain[m.diffCur])
	}
	if tail := stripANSI(m.pageSpec().Tail(m)); strings.Contains(tail, "no match") {
		t.Fatalf("whole-file view tail should show matches, got %q", tail)
	}
}

func TestDiffSearchFallbackNoneInFileKeepsOldBehavior(t *testing.T) {
	_, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	m = startSearch(t, m, "zzzz_no_such_text")
	if m.fileHits != 0 || m.searchFallbackAvailable() {
		t.Fatalf("fileHits=%d fallback=%v, want 0/false", m.fileHits, m.searchFallbackAvailable())
	}
	if tail := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(tail, "/zzzz_no_such_text  no match  ") {
		t.Fatalf("tail = %q, want plain no match", tail)
	}
	if hint := stripANSI(m.pageSpec().Hint(m)); strings.Contains(hint, "whole file") {
		t.Fatalf("hint must not offer whole file when the file has no match: %q", hint)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd != nil {
		t.Fatal("Enter without a whole-file hit must not reload")
	}
	if m.diffFull || m.searchQuery != "zzzz_no_such_text" || m.searchMode {
		t.Fatalf("Enter should only keep the query: full=%v q=%q mode=%v", m.diffFull, m.searchQuery, m.searchMode)
	}
}

func TestDiffSearchFallbackCachesAcrossQueriesAndReloadResets(t *testing.T) {
	repo, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	shows := 0
	repo.OnCommand = func(args []string) {
		if len(args) > 0 && args[0] == "show" {
			shows++
		}
	}
	m = startSearch(t, m, "nope_xyz")
	if shows != 1 {
		t.Fatalf("first query started %d reads, want 1", shows)
	}
	// Keep typing over the same cached lines: no new git process. Clear the
	// query first (Ctrl+U) and type the marker.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	m = nm.(model)
	if m.searchQuery != "" {
		t.Fatalf("ctrl+u should clear query, got %q", m.searchQuery)
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("UNIQUE_MARKER")})
	m = nm.(model)
	if cmd != nil {
		t.Fatal("query change over cached lines must not schedule another read")
	}
	if shows != 1 {
		t.Fatalf("second query started %d reads total, want 1 (cache reused)", shows)
	}
	if !m.searchFallbackAvailable() || m.fileHits != 1 {
		t.Fatalf("cached recount: hits=%d fallback=%v", m.fileHits, m.searchFallbackAvailable())
	}
	// A stale read for another file, generation or scope is dropped.
	nm, _ = m.Update(diffFileSearchMsg{key: "other\x00a.txt", gen: m.fileSearchGen, scope: m.rangeKey(), lines: []string{"UNIQUE_MARKER"}})
	m = nm.(model)
	if m.fileHits != 1 {
		t.Fatalf("stale key message changed hits to %d", m.fileHits)
	}
	nm, _ = m.Update(diffFileSearchMsg{key: m.fileHeadKey(), gen: m.fileSearchGen - 1, scope: m.rangeKey(), lines: []string{"UNIQUE_MARKER UNIQUE_MARKER"}})
	m = nm.(model)
	if m.fileHits != 1 {
		t.Fatalf("stale gen message changed hits to %d", m.fileHits)
	}
	// Esc clears the query and whole-file hits but keeps the cached lines
	// for the same file; retyping the query reuses them without a new read.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.searchMode || m.searchQuery != "" || m.fileHits != 0 || m.fileSearchQ != "" {
		t.Fatalf("Esc must clear search and whole-file hits: q=%q hits=%d q2=%q",
			m.searchQuery, m.fileHits, m.fileSearchQ)
	}
	if !m.fileSearchReady || m.fileSearchKey == "" {
		t.Fatal("Esc should keep the cached whole-file lines for this file")
	}
	m = pressKey(m, "/")
	for _, r := range "UNIQUE_MARKER" {
		nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
		if cmd != nil {
			t.Fatal("retyping after Esc must reuse cached lines")
		}
	}
	if shows != 1 || !m.searchFallbackAvailable() {
		t.Fatalf("after retype: shows=%d avail=%v", shows, m.searchFallbackAvailable())
	}
	// Leave the input (Esc clears the query but keeps the cache), then reload.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.searchMode || m.searchQuery != "" {
		t.Fatal("Esc should leave the input and clear the query")
	}
	// Reload invalidates any cached file lines too.
	nm, cmd = m.Update(keyMsgFor("r"))
	m = nm.(model)
	if cmd == nil {
		t.Fatal("r must reload")
	}
	m = runCmd(m, cmd)
	if m.fileSearchKey != "" || m.fileSearchReady || m.fileHits != 0 || m.searchQuery != "" {
		t.Fatalf("reload should clear search and cache: key=%q ready=%v hits=%d q=%q",
			m.fileSearchKey, m.fileSearchReady, m.fileHits, m.searchQuery)
	}
	m = startSearch(t, m, "UNIQUE_MARKER")
	if shows != 2 {
		t.Fatalf("search after reload started %d reads total, want 2", shows)
	}
	if !m.searchFallbackAvailable() {
		t.Fatal("fallback should be available after reload")
	}
	// Closing the diff clears the fallback state and drops late results.
	nm, _ = m.Update(keyMsgFor("esc"))
	m = nm.(model)
	m = pressKey(m, "esc")
	if m.cur != pageTree {
		t.Fatalf("Esc twice should return to the tree, cur=%v", m.cur)
	}
	if m.fileHits != 0 || m.fileSearchKey != "" || m.fileSearchReady || m.searchFallbackAvailable() {
		t.Fatalf("closeDiff left fallback state: hits=%d key=%q ready=%v", m.fileHits, m.fileSearchKey, m.fileSearchReady)
	}
	nm, _ = m.Update(diffFileSearchMsg{key: "master\x00a.txt", gen: m.fileSearchGen - 1, scope: m.rangeKey(), lines: []string{"UNIQUE_MARKER"}})
	m = nm.(model)
	if m.fileHits != 0 {
		t.Fatalf("late result polluted closed diff: hits=%d", m.fileHits)
	}
}

func TestDiffSearchFallbackWholeFileViewDoesNotTrigger(t *testing.T) {
	_, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	// Switch to the whole-file view first (f), then search a missing term.
	nm, cmd := m.Update(keyMsgFor("f"))
	m = nm.(model)
	m = runCmd(m, cmd)
	if !m.diffFull {
		t.Fatal("f should switch to whole-file view")
	}
	nm, _ = m.Update(keyMsgFor("/"))
	m = nm.(model)
	var fetch tea.Cmd
	for _, r := range "zzzz_missing" {
		nm, c := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
		fetch = c
	}
	if fetch != nil {

		t.Fatal("whole-file view must not schedule a fallback read")
	}
	if m.fileHits != 0 || m.searchFallbackAvailable() {
		t.Fatalf("whole-file view fallback state: hits=%d avail=%v", m.fileHits, m.searchFallbackAvailable())
	}
	if tail := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(tail, "/zzzz_missing  no match  ") {
		t.Fatalf("tail = %q", tail)
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd != nil || m.notice != "" {
		t.Fatalf("Enter in whole-file view must not reload or notice: cmd=%v notice=%q", cmd != nil, m.notice)
	}
}

func TestDiffSearchFallbackClearQueryClearsHits(t *testing.T) {
	_, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	m = startSearch(t, m, "UNIQUE_MARKER")
	if !m.searchFallbackAvailable() {
		t.Fatal("expected fallback available")
	}
	// Esc in the input clears query and fallback state.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.searchQuery != "" || m.fileHits != 0 || m.fileSearchQ != "" || m.searchFallbackAvailable() {
		t.Fatalf("Esc clear left state: q=%q hits=%d q2=%q", m.searchQuery, m.fileHits, m.fileSearchQ)
	}
	if tail := stripANSI(m.pageSpec().Tail(m)); strings.Contains(tail, "no match") || strings.Contains(tail, "in file") {
		t.Fatalf("cleared tail = %q", tail)
	}
}

func TestDiffSearchFallbackEnterWhileReadInFlight(t *testing.T) {
	_, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	var fetch tea.Cmd
	for _, r := range "UNIQUE_MARKER" {
		nm, c := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
		if c != nil {
			fetch = c
		}
	}
	if fetch == nil || !m.fileSearchPending {
		t.Fatalf("expected a pending whole-file read: pending=%v fetch=%v", m.fileSearchPending, fetch != nil)
	}
	// Enter arrives before the read lands: it leaves the input and remembers
	// the fallback; the switch happens when the read delivers matches.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.searchMode || cmd != nil || m.diffFull {
		t.Fatalf("early Enter: mode=%v cmd=%v full=%v", m.searchMode, cmd != nil, m.diffFull)
	}
	if !m.fallbackOnReady {
		t.Fatal("early Enter should remember the pending fallback")
	}
	nm, cmd = m.Update(fetch())
	m = nm.(model)
	if cmd == nil || !m.diffFull || !m.diffFullFallback {
		t.Fatalf("read landing should perform the fallback: cmd=%v full=%v flag=%v", cmd != nil, m.diffFull, m.diffFullFallback)
	}
	if m.fallbackOnReady {
		t.Fatal("fallbackOnReady should clear once performed")
	}
	m = runCmd(m, cmd)
	if len(m.searchHits) == 0 || !strings.Contains(m.diffPlain[m.diffCur], "UNIQUE_MARKER") {
		t.Fatalf("after fallback reload: hits=%v cur=%d", m.searchHits, m.diffCur)
	}
	// Opening another file from the tree leaves the transient whole-file
	// view behind.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	m = pressKey(m, "esc")
	if m.cur != pageTree {
		t.Fatalf("expected tree, cur=%v", m.cur)
	}
	if m.diffFull {
		t.Fatal("closing the diff should reset the fallback whole-file view")
	}
}

func TestDiffSearchFallbackFailedReadIsRetryable(t *testing.T) {
	_, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	var fetch tea.Cmd
	for _, r := range "UNIQUE_MARKER" {
		nm, c := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
		if c != nil {
			fetch = c
		}
	}
	if fetch == nil {
		t.Fatal("expected a whole-file read")
	}
	// Simulate a failed read: ok=false must not cache an empty ready file.
	nm, _ = m.Update(diffFileSearchMsg{key: m.fileHeadKey(), gen: m.fileSearchGen, scope: m.rangeKey(), lines: nil, ok: false})
	m = nm.(model)
	if m.fileSearchReady || m.fileSearchPending || m.fileSearchKey != "" || m.fileHits != 0 {
		t.Fatalf("failed read state: ready=%v pending=%v key=%q hits=%d",
			m.fileSearchReady, m.fileSearchPending, m.fileSearchKey, m.fileHits)
	}
	// The stale command result arriving afterwards is dropped (old gen).
	nm, _ = m.Update(fetch())
	m = nm.(model)
	if m.fileSearchReady {
		t.Fatal("stale read result must not mark the cache ready")
	}
	// A later refresh retries the read.
	m.searchQuery = "UNIQUE_MARKER!"
	if cmd := m.refreshSearch(true); cmd == nil {
		t.Fatal("refresh after failed read should retry the whole-file read")
	}
	_ = fetch
}

func TestDiffSearchFallbackSkipsNoHunkDiffs(t *testing.T) {
	_, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	// A diff with no hunks (e.g. whitespace-only with -w or a pure rename)
	// cannot show whole-file matches in whole-file view either, so the
	// fallback must not trigger.
	m.diffLines = []string{"(no changes)"}
	m.diffPlain = plainTexts(m.diffLines)
	m.diffHasContent = diffPlainHasContent(m.diffPlain)
	m.diffHunks = nil
	m.diffLower = lowerRuneLines(m.diffPlain)
	m.diffMeta = parseDiffMeta(m.diffPlain, m.diffWidth())
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	for _, r := range "UNIQUE_MARKER" {
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
		if cmd != nil {
			t.Fatal("no-hunk diff must not schedule a whole-file read")
		}
	}
	if m.fileHits != 0 || m.searchFallbackAvailable() {
		t.Fatalf("no-hunk fallback state: hits=%d avail=%v", m.fileHits, m.searchFallbackAvailable())
	}
	if tail := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(tail, "/UNIQUE_MARKER  no match  ") {
		t.Fatalf("tail = %q, want plain no match", tail)
	}
}

func TestDiffSearchFallbackCacheSurvivesLayoutRerender(t *testing.T) {
	repo, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	shows := 0
	repo.OnCommand = func(args []string) {
		if len(args) > 0 && args[0] == "show" {
			shows++
		}
	}
	m = startSearch(t, m, "UNIQUE_MARKER")
	if shows != 1 {
		t.Fatalf("initial read count = %d, want 1", shows)
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if !m.diffFull {
		t.Fatal("Enter should switch to whole file")
	}
	// Rerender through the layout key (s) with the query kept: the whole-file
	// cache is still valid for this file.
	m.diffFull = false
	nm, cmd := m.Update(keyMsgFor("s"))
	m = nm.(model)
	m = runCmd(m, cmd)
	if shows != 1 {
		t.Fatalf("layout rerender started %d reads, want 1 (cache kept)", shows)
	}
	if m.searchQuery != "UNIQUE_MARKER" || len(m.searchHits) != 0 {
		t.Fatalf("query/hits after rerender: q=%q hits=%v", m.searchQuery, m.searchHits)
	}
}
