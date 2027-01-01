package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// newWhitespaceModelRepo builds a repo whose working tree has one real change
// (a.txt) and one whitespace-only change (b.txt: "alpha   beta" -> "alpha beta").
// With onlyWS the repo has just the whitespace-only change.
func newWhitespaceModelRepo(t *testing.T, onlyWS bool) (*git.Repository, model) {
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
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "one\ntwo\n")
	write("b.txt", "alpha   beta\n")
	run("add", "-A")
	run("commit", "-qm", "one")
	if !onlyWS {
		write("a.txt", "one\nTWO\n")
	}
	write("b.txt", "alpha beta\n")

	repo := git.Open(dir)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 140, 30
	return repo, m
}

func treeHasFile(m model, path string) bool {
	for _, f := range m.files {
		if f.Path == path {
			return true
		}
	}
	return false
}

func treeTitleText(m model) string {
	return stripANSI(m.pageSpec().Title(m))
}

func TestTreeWhitespaceKeyHidesWhitespaceOnlyFile(t *testing.T) {
	_, m := newWhitespaceModelRepo(t, false)
	if !treeHasFile(m, "b.txt") || !treeHasFile(m, "a.txt") {
		t.Fatalf("setup: files = %v", m.files)
	}
	if strings.Contains(treeTitleText(m), "[ignore-ws]") {
		t.Fatalf("badge shown while off: %q", treeTitleText(m))
	}
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "W whitespace") {
		t.Fatalf("tree hint missing W whitespace: %q", hint)
	}
	genBefore := m.reloadGen
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = nm.(model)
	if !m.diffIgnoreWS {
		t.Fatal("W must enable ignore whitespace")
	}
	if cmd == nil || m.reloadGen != genBefore+1 || !m.reloading {
		t.Fatalf("W: cmd=%v gen=%d/%d reloading=%v", cmd != nil, m.reloadGen, genBefore, m.reloading)
	}
	if title := treeTitleText(m); !strings.Contains(title, "[ignore-ws]") {
		t.Fatalf("tree title missing [ignore-ws] badge: %q", title)
	}
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "W whitespace") {
		t.Fatalf("tree hint missing W whitespace: %q", hint)
	}
	m = runCmd(m, cmd)
	if treeHasFile(m, "b.txt") {
		t.Fatalf("whitespace-only b.txt still listed: %v", m.files)
	}
	if !treeHasFile(m, "a.txt") {
		t.Fatalf("real change a.txt dropped: %v", m.files)
	}
	if !m.hiddenWS["b.txt"] || len(m.hiddenWS) != 1 {
		t.Fatalf("hiddenWS = %v, want {b.txt}", m.hiddenWS)
	}
	// Toggle back off: b.txt returns and the count resets.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = nm.(model)
	if m.diffIgnoreWS || cmd == nil {
		t.Fatalf("second W: ignoreWS=%v cmd=%v", m.diffIgnoreWS, cmd != nil)
	}
	m = runCmd(m, cmd)
	if !treeHasFile(m, "b.txt") {
		t.Fatalf("b.txt not restored: %v", m.files)
	}
	if len(m.hiddenWS) != 0 {
		t.Fatalf("hiddenWS = %v, want empty", m.hiddenWS)
	}
	if strings.Contains(treeTitleText(m), "[ignore-ws]") {
		t.Fatalf("badge still shown while off: %q", treeTitleText(m))
	}
}

func TestTreeWhitespaceEmptyState(t *testing.T) {
	_, m := newWhitespaceModelRepo(t, true)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = runCmd(nm.(model), cmd)
	if len(m.files) != 0 {
		t.Fatalf("expected empty list under ignore-whitespace, got %v", m.files)
	}
	if !m.hiddenWS["b.txt"] || len(m.hiddenWS) != 1 {
		t.Fatalf("hiddenWS = %v, want {b.txt}", m.hiddenWS)
	}
	lines := m.emptyTreeLines()
	if len(lines) < 3 {
		t.Fatalf("empty state lines = %v", lines)
	}
	head := stripANSI(lines[0])
	if !strings.Contains(head, "only whitespace-only changes (1 hidden)") {
		t.Fatalf("empty head = %q", head)
	}
	if foot := stripANSI(lines[len(lines)-1]); !strings.Contains(foot, "W show them") {
		t.Fatalf("empty foot = %q", foot)
	}
	// Turning the view off leaves the ordinary empty state (no whitespace
	// message, count cleared).
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = runCmd(nm.(model), cmd)
	if len(m.hiddenWS) != 0 {
		t.Fatalf("hiddenWS after off = %v, want empty", m.hiddenWS)
	}
	if head := stripANSI(m.emptyTreeLines()[0]); strings.Contains(head, "whitespace-only") {
		t.Fatalf("whitespace empty state still shown after off: %q", head)
	}
}

func TestTreeAndDiffWhitespaceShareState(t *testing.T) {
	_, m := newWhitespaceModelRepo(t, false)
	// Seed a comment on the whitespace-only file through the store so the
	// outdated computation sees it, then toggle from the tree page.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = runCmd(nm.(model), cmd)
	if !m.diffIgnoreWS {
		t.Fatal("W did not enable ignore whitespace")
	}
	// Open a.txt in the diff page: its title carries the badge from the shared
	// state.
	m.cursor = firstFileRow(m)
	if cur := m.currentNode(); cur == nil || cur.IsDir || cur.File == nil || cur.File.Path != "a.txt" {
		t.Fatalf("cursor node = %+v", m.currentNode())
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur = %v, want diff", m.cur)
	}
	if title := stripANSI(m.pageSpec().Title(m)); !strings.Contains(title, "[ignore-ws]") {
		t.Fatalf("diff title missing [ignore-ws] badge: %q", title)
	}
	// Toggle off from the diff page and return to the tree: the badge is gone
	// there too.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	m = runCmd(nm.(model), cmd)
	if m.diffIgnoreWS {
		t.Fatal("w did not disable ignore whitespace")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = runCmd(nm.(model), nil)
	if m.cur != pageTree {
		t.Fatalf("cur = %v, want tree", m.cur)
	}
	if strings.Contains(treeTitleText(m), "[ignore-ws]") {
		t.Fatalf("tree badge still shown after diff w off: %q", treeTitleText(m))
	}
}

func TestTreeWhitespaceKeepsCommentOutdatedState(t *testing.T) {
	_, m := newWhitespaceModelRepo(t, false)
	// Add a real (anchored) comment on the whitespace-only file b.txt through
	// the diff page's comment path, then return to the tree.
	m.cur = pageDiff
	m.diffPath = "b.txt"
	m.diffFile = m.fileAt("b.txt")
	m.base = m.base.Resolved(m.repo)
	m.head = m.head.Resolved(m.repo)
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 1, "alpha beta", "check spacing")
	c, ok := m.commentFor(0, 1)
	if !ok {
		t.Fatal("comment not created")
	}
	if m.isOutdated("b.txt", c.ID) {
		t.Fatal("fresh comment must not be outdated")
	}
	m.cur = pageTree
	m.diffPath = ""
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = runCmd(nm.(model), cmd)
	if treeHasFile(m, "b.txt") {
		t.Fatal("b.txt should be hidden under ignore-whitespace")
	}
	if m.isOutdated("b.txt", c.ID) {
		t.Fatal("hiding a whitespace-only file must not make its comment outdated")
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = runCmd(nm.(model), cmd)
	if !treeHasFile(m, "b.txt") {
		t.Fatal("b.txt should be listed again")
	}
	if m.isOutdated("b.txt", c.ID) {
		t.Fatal("comment flipped outdated after toggling back")
	}
}

func TestTreeWhitespaceKeymapAndDocs(t *testing.T) {
	if e, ok := keymapByID["tree-ignore-whitespace"]; !ok || e.Keys != "W" || e.Ctx != ctxTree || e.HintKey != "W" || e.Short != "whitespace" {
		t.Fatalf("keymap entry = %+v (ok=%v)", e, ok)
	}
	rawBytes, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	raw := string(rawBytes)
	if !strings.Contains(raw, "| `W` | toggle ignoring whitespace-only changes (reloads the change list) |") {
		t.Fatal("README keymap missing tree W whitespace row")
	}
}

func TestTreeWhitespacePreservesHiddenReviewedMarkOnPersist(t *testing.T) {
	_, m := newWhitespaceModelRepo(t, false)
	// Mark the whitespace-only file b.txt reviewed while it is visible, then
	// hide it with W and mark a.txt reviewed: persisting a.txt must not delete
	// b.txt's stored mark.
	m.setTreeNodeReviewed("b.txt", true)
	m.persist("b.txt")
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = runCmd(nm.(model), cmd)
	if treeHasFile(m, "b.txt") {
		t.Fatal("b.txt should be hidden")
	}
	if !m.savedMarks["b.txt"] {
		t.Fatalf("savedMarks lost the hidden mark: %v", m.savedMarks)
	}
	m.setTreeNodeReviewed("a.txt", true)
	m.persist("a.txt")
	if !m.savedMarks["b.txt"] {
		t.Fatalf("persist dropped the hidden mark: %v", m.savedMarks)
	}
	stored := m.store.Load(m.rangeKey(), []string{"a.txt", "b.txt"}, m.fingerprints)
	if !stored["b.txt"] {
		t.Fatal("stored mark for the hidden whitespace-only file was deleted")
	}
	// Showing it again brings the mark back on the row.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = runCmd(nm.(model), cmd)
	if f := m.fileAt("b.txt"); f == nil || !f.Reviewed {
		t.Fatalf("hidden mark not restored after W off: %+v", f)
	}
}

func TestTreeWhitespaceKeyWithoutRepoOnlyFlips(t *testing.T) {
	m := testModel(2)
	m.width, m.height = 120, 30
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m = nm.(model)
	if !m.diffIgnoreWS || cmd != nil {
		t.Fatalf("W without repo: ignoreWS=%v cmd=%v", m.diffIgnoreWS, cmd != nil)
	}
}

func TestTreeWhitespaceEmptyStateMergesLowAttention(t *testing.T) {
	m := model{files: []diff.FileEntry{{Path: "x.lock", LowAttention: true}}, width: 80, height: 20, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.diffIgnoreWS = true
	m.hiddenWS = map[string]bool{"b.txt": true}
	m.rebuild()
	lines := m.emptyTreeLines()
	head := stripANSI(lines[0])
	if !strings.Contains(head, "only low-attention or whitespace-only changes (2 hidden)") {
		t.Fatalf("merged empty head = %q", head)
	}
	foot := stripANSI(lines[len(lines)-1])
	if !strings.Contains(foot, "W show whitespace-only") || !strings.Contains(foot, "a include low-attention") {
		t.Fatalf("merged empty foot = %q", foot)
	}
}

func TestTreeWhitespaceUnknownHiddenCountEmptyState(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 20
	m.diffIgnoreWS = true
	m.hiddenWS = nil // full listing failed: count unknown
	lines := m.emptyTreeLines()
	view := stripANSI(strings.Join(lines, "\n"))
	if !strings.Contains(view, "no visible changes") || !strings.Contains(view, "W show them") {
		t.Fatalf("unknown-count empty state = %q", view)
	}
	// A known empty hidden set (no changes at all) keeps the ordinary message.
	_, m2 := newWhitespaceModelRepo(t, false)
	nm, cmd := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
	m2 = runCmd(nm.(model), cmd)
	if m2.hiddenWS == nil {
		t.Fatal("successful listing must leave hiddenWS non-nil")
	}
}
