package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

func newModelRepo(t *testing.T) (*git.Repository, model) {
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
	write("b.txt", "beta\n")
	run("add", "-A")
	run("commit", "-qm", "one")
	write("a.txt", "one\nTWO\n")
	write("b.txt", "beta changed\n")

	repo := git.Open(dir)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	return repo, m
}

// runCmd drains a tea.Cmd synchronously, as the preview tool does.
func runCmd(m model, cmd tea.Cmd) model {
	for cmd != nil {
		msg := cmd()
		if msg == nil {
			break
		}
		var nm tea.Model
		nm, cmd = m.Update(msg)
		m = nm.(model)
	}
	return m
}

func firstFileRow(m model) int {
	for i, r := range m.rows {
		if !r.Node.IsDir {
			return i
		}
	}
	return 0
}

func TestOpenDiffMarksReviewedAndPersists(t *testing.T) {
	repo, m := newModelRepo(t)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur = %v, want diff", m.cur)
	}
	if !m.diffFile.Reviewed {
		t.Fatalf("opening diff should mark the file reviewed")
	}

	// A new model over the same repo restores the mark.
	m2, err := New(repo, "HEAD",
		Options{Theme: DefaultOptions().Theme, Icons: false})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range m2.files {
		if f.Path == m.diffPath && f.Reviewed {
			found = true
		}
	}
	if !found {
		t.Fatalf("review mark for %q not restored", m.diffPath)
	}
}

func TestAsyncReload(t *testing.T) {
	_, m := newModelRepo(t)
	before := len(m.files)
	// Add another change on disk, then refresh asynchronously.
	dir := m.repo.Dir
	if err := os.WriteFile(filepath.Join(dir, "c.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if !m.reloading {
		t.Fatalf("reload should set reloading state")
	}
	if cmd == nil {
		t.Fatalf("reload should return a command")
	}
	m = runCmd(m, cmd)
	if m.reloading {
		t.Fatalf("reloading should clear after message")
	}
	if len(m.files) != before+1 {
		t.Fatalf("files = %d, want %d", len(m.files), before+1)
	}
}

func TestAsyncReloadDropsStaleResult(t *testing.T) {
	_, m := newModelRepo(t)
	m.reloadGen = 5
	nm, _ := m.Update(reloadMsg{gen: 4, files: nil})
	mm := nm.(model)
	if len(mm.files) == 0 {
		t.Fatalf("stale reload result must be dropped")
	}
}

func TestReloadErrorIsShown(t *testing.T) {
	_, m := newModelRepo(t)
	nm, _ := m.Update(reloadMsg{gen: m.reloadGen, err: os.ErrPermission})
	mm := nm.(model)
	if mm.listErr == "" {
		t.Fatalf("reload error should be stored for display")
	}
	if !strings.Contains(stripANSI(mm.viewTree()), "git failed") {
		t.Fatalf("tree view should show git failure")
	}
}

func TestPickerFuzzySearch(t *testing.T) {
	repo, _ := newModelRepo(t)
	// Create branches to search.
	for _, name := range []string{"feature/retro_review-workflow", "other"} {
		cmd := exec.Command("git", "branch", name)
		cmd.Dir = repo.Dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("branch %s: %v\n%s", name, err, out)
		}
	}
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.picker = newPicker(m, editBase)
	m.cur = pagePicker
	if len(m.picker.branches) < 3 {
		t.Fatalf("branches = %d, want >=3", len(m.picker.branches))
	}
	// "/" enters search; typing chars filters and does not trigger b/h.
	for _, k := range []string{"/", "r", "t", "w"} {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		m = nm.(model)
	}
	if m.picker.editing != editBase || m.picker.filter != "rtw" {
		t.Fatalf("typing in search changed editing side or filter: side=%v filter=%q", m.picker.editing, m.picker.filter)
	}
	// Typing b/h in search is filter input, not a side switch.
	for _, k := range []string{"b", "h"} {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		m = nm.(model)
	}
	if m.picker.editing != editBase || m.picker.filter != "rtwbh" {
		t.Fatalf("b/h in search changed side or were swallowed: side=%v filter=%q", m.picker.editing, m.picker.filter)
	}
	// Backspace removes the two typed keys so the original query matches.
	for _, k := range []string{"backspace", "backspace"} {
		nm, _ := m.Update(keyMsgFor(k))
		m = nm.(model)
	}
	if m.picker.filter != "rtw" {
		t.Fatalf("filter = %q, want rtw", m.picker.filter)
	}
	vis := m.picker.visibleBranches()
	if len(vis) == 0 || vis[0].ref.Branch != "feature/retro_review-workflow" {
		t.Fatalf("visible = %+v", vis)
	}
	// esc leaves search first
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.picker.searching || m.picker.filter != "" {
		t.Fatalf("esc should clear search before closing")
	}
	if m.cur != pagePicker {
		t.Fatalf("first esc must keep the picker open")
	}
}

func TestPickerSelectBranchAndReload(t *testing.T) {
	repo, m := newModelRepo(t)
	cmd := exec.Command("git", "branch", "side")
	cmd.Dir = repo.Dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("branch side: %v\n%s", err, out)
	}
	m.picker = newPicker(m, editHead)
	m.cur = pagePicker
	// put cursor on "side" in the branch column
	for i, it := range m.picker.branches {
		if it.ref.Branch == "side" {
			m.picker.bcursor = i
		}
	}
	m.picker.loadCommits(m)
	m.picker.col = 0
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.cur != pageTree {
		t.Fatalf("enter on a branch should finish picking")
	}
	if m.head.Branch != "side" {
		t.Fatalf("head = %q, want side", m.head.Branch)
	}
}

func TestMouseWheelAndDoubleClick(t *testing.T) {
	_, m := newModelRepo(t)
	m.cursor = 0
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 1, Y: 5})
	m = nm.(model)
	if m.cursor != 0 {
		t.Fatalf("wheel down moved the tree cursor to %d, want 0", m.cursor)
	}

	// Double-click on the first file row opens the diff.
	row := firstFileRow(m)
	m.cursor = 0
	m.offset = 0
	// bubbletea Y is 0-based: title=0, rule=1, root=2, first row=3.
	y := row + 3
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("double click should open diff, cur=%v", m.cur)
	}
}

func TestMouseWheelDoesNotKeepCursorOutOfView(t *testing.T) {
	_, m := newModelRepo(t)
	m.height = 10
	// Fill the tree with rows so the wheel can scroll past the viewport.
	for i := 0; i < 20; i++ {
		name := "f" + itoa(i) + ".txt"
		m.rows = append(m.rows, diff.Row{Node: &diff.TreeNode{Name: name, Path: name}})
	}
	m.cursor = 0
	m.offset = 0
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 1, Y: 5})
	m = nm.(model)
	if m.offset == 0 {
		t.Fatalf("wheel down did not scroll the tree viewport")
	}
	if m.cursor != 0 {
		t.Fatalf("wheel down moved cursor to %d, want 0", m.cursor)
	}
	if got := m.treeTop(); got != m.offset {
		t.Fatalf("treeTop = %d, offset = %d", got, m.offset)
	}
	// An unrelated message (a notice expiring) must not snap the view back to
	// the scrolled-away cursor.
	m.noticeGen = 1
	nm, _ = m.Update(noticeExpiredMsg{gen: 1})
	m = nm.(model)
	if m.offset == 0 {
		t.Fatalf("expiring notice reset the scrolled tree viewport")
	}
	// Keyboard movement brings the cursor back into view.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = nm.(model)
	if m.cursor != 1 {
		t.Fatalf("j cursor = %d, want 1", m.cursor)
	}
	if pos := m.cursor; pos < m.offset || pos >= m.offset+m.treeViewport().listRows() {
		t.Fatalf("keyboard move left cursor out of view: cursor=%d offset=%d", m.cursor, m.offset)
	}
}

func TestWheelScrollsEveryPageWithoutMovingCursor(t *testing.T) {
	// Ref picker: wheel over each column scrolls only that column's offset.
	m := openPickerModel(t)
	for i := 0; i < 30; i++ {
		m.picker.branches = append(m.picker.branches, refItem{kind: refBranch, ref: refItemBranch("zzz" + itoa(i))})
	}
	m.picker.commits = nil
	for i := 0; i < 30; i++ {
		m.picker.commits = append(m.picker.commits, refItem{kind: refCommit, ref: refItemBranch("c" + itoa(i))})
	}
	m.width, m.height = 100, 12
	m.picker.col = 1
	m.picker.coffset, m.picker.boffset = 0, 0
	leftW, _ := m.pickerColumns()
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: leftW + 4, Y: 4})
	m = nm.(model)
	if m.picker.coffset != 3 {
		t.Fatalf("commit column wheel scroll: coffset = %d, want 3", m.picker.coffset)
	}
	if m.picker.ccursor != 0 {
		t.Fatalf("commit wheel moved ccursor to %d, want 0", m.picker.ccursor)
	}
	if m.picker.boffset != 0 || m.picker.bcursor != 0 || m.picker.col != 1 {
		t.Fatalf("commit wheel changed branch state: boffset=%d bcursor=%d col=%d", m.picker.boffset, m.picker.bcursor, m.picker.col)
	}
	beforeCC := m.picker.ccursor
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 2, Y: 4})
	m = nm.(model)
	if m.picker.boffset != 3 {
		t.Fatalf("branch column wheel scroll: boffset = %d, want 3", m.picker.boffset)
	}
	if m.picker.bcursor != 0 || m.picker.ccursor != beforeCC || m.picker.col != 1 {
		t.Fatalf("branch wheel moved a cursor or focus: bcursor=%d ccursor=%d col=%d", m.picker.bcursor, m.picker.ccursor, m.picker.col)
	}
	// Click on a visible row maps to the scrolled window.
	before := m
	vp := m.pickerViewport()
	top := vp.clamp(m.picker.coffset, len(m.picker.commits))
	want := before.listIndexAt(4, vp, top, len(before.picker.commits))
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: leftW + 4, Y: 4})
	m = nm.(model)
	if want >= 0 && m.picker.ccursor != want {
		t.Fatalf("click after wheel selected %d, want %d", m.picker.ccursor, want)
	}

	// Repo picker: wheel scrolls offset, cursor stays.
	rm, _ := repoPickerModel(t)
	rm.width, rm.height = 100, 10
	rm.rps.rows = nil
	for i := 0; i < 20; i++ {
		rm.rps.rows = append(rm.rps.rows, repoRow{Node: &repoNode{Name: "r" + itoa(i), IsDir: true, Expanded: true}})
	}
	rm.rps.cursor = 0
	rm.rps.offset = 0
	nm, _ = rm.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 5, Y: 5})
	rm = nm.(model)
	if rm.rps.offset != 3 || rm.rps.cursor != 0 {
		t.Fatalf("repo wheel: offset=%d cursor=%d, want 3/0", rm.rps.offset, rm.rps.cursor)
	}

	// Claude picker: wheel scrolls offset, cursor stays.
	cm := claudeTestModel(t)
	cm.claudePage.discover = func(string) []claude.Session {
		var out []claude.Session
		for i := 0; i < 20; i++ {
			out = append(out, claude.Session{PID: i + 1, SessionID: "b" + itoa(i), Name: "b" + itoa(i), Socket: "/tmp/x.sock", Token: "h"})
		}
		return out
	}
	cm.claudePage.alive = func(claude.Session) bool { return true }
	nm, _ = cm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	cm = nm.(model)
	cm.width, cm.height = 100, 10
	cm.claudePage.cursor, cm.claudePage.offset = 0, 0
	nm, _ = cm.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 5, Y: 5})
	cm = nm.(model)
	if cm.claudePage.offset != 3 || cm.claudePage.cursor != 0 {
		t.Fatalf("claude wheel: offset=%d cursor=%d, want 3/0", cm.claudePage.offset, cm.claudePage.cursor)
	}

	// Help page: wheel scrolls the help viewport.
	hm := testModel(0)
	hm.width, hm.height = 80, 10
	hm.showHelp = true
	hm.helpOff = 0
	nm, _ = hm.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 5, Y: 5})
	hm = nm.(model)
	if hm.helpOff != 3 {
		t.Fatalf("help wheel: helpOff = %d, want 3", hm.helpOff)
	}
	nm, _ = hm.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 5, Y: 5})
	hm = nm.(model)
	if hm.helpOff != 0 {
		t.Fatalf("help wheel up: helpOff = %d, want 0", hm.helpOff)
	}
}
