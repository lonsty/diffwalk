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

// quickRepo builds a repository with n commits and returns it. The branch is
// "work" so the local-main/master fallback in AutoBase does not apply unless
// the caller asks for it.
func quickRepo(t *testing.T, n int, branch string) (*git.Repository, string) {
	t.Helper()
	dir := t.TempDir()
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
	run("init", "-q", "-b", branch)
	for i := 0; i < n; i++ {
		name := filepath.Join(dir, "f.txt")
		body := strings.Repeat("x", i+1) + "\n"
		if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		run("add", "-A")
		run("commit", "-qm", "c"+string(rune('0'+i)))
	}
	return git.Open(dir), dir
}

func quickLabels(qs []quickPick) []string {
	out := make([]string, len(qs))
	for i, q := range qs {
		out[i] = q.label
	}
	return out
}

func TestQuickPicksSetAndOrder(t *testing.T) {
	repo, dir := quickRepo(t, 6, "work")
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("update-ref", "refs/remotes/origin/main", "HEAD")
	run("remote", "add", "origin", "/nonexistent")
	repo = git.Open(dir)

	qs := computeQuickPicks(repo, repo.HeadSnapshot(), 1)
	labels := quickLabels(qs)
	want := []string{"origin/main", "last 1"}
	if strings.Join(labels, "|") != strings.Join(want, "|") {
		t.Fatalf("labels = %v, want %v", labels, want)
	}
	if qs[0].key != 1 || qs[1].key != 2 {
		t.Fatalf("keys = %d %d, want 1 2", qs[0].key, qs[1].key)
	}
	if qs[1].keyLabel() != "²" {
		t.Fatalf("keyLabel = %q, want ²", qs[1].keyLabel())
	}
	if !qs[1].editing {
		t.Fatalf("last-n entry should be editable")
	}
	if qs[1].source.Behind != 1 || qs[1].target.Branch != "work" || qs[1].target.Commit != "" || qs[1].target.Behind != 0 {
		t.Fatalf("last 1 = %+v, want behind 1 source and normalized branch target", qs[1])
	}
	if qs[0].target != (git.Ref{}) || qs[0].source.Branch != "origin/main" {
		t.Fatalf("baseline = %+v", qs[0])
	}
}

func TestQuickPicksHideWhenHistoryShort(t *testing.T) {
	repo, _ := quickRepo(t, 2, "work")
	qs := computeQuickPicks(repo, repo.HeadSnapshot(), 1)
	// 2 commits: HEAD~1 exists, HEAD~2 does not.
	labels := strings.Join(quickLabels(qs), "|")
	if !strings.Contains(labels, "last 1") {
		t.Fatalf("2 commits should offer last 1: %v", quickLabels(qs))
	}
	if strings.Contains(labels, "HEAD~1→wt") {
		t.Fatalf("HEAD~1→wt quick pick must be gone: %v", quickLabels(qs))
	}
	// Asking for n=2 with only 2 commits keeps the editable entry visible so
	// the user can type another n, with no source ref yet.
	qs = computeQuickPicks(repo, repo.HeadSnapshot(), 2)
	for _, q := range qs {
		if q.editing {
			if q.source.Rev() != "" {
				t.Fatalf("unavailable last-2 should carry no source: %+v", q)
			}
			if q.label != "last 2" {
				t.Fatalf("label = %q, want last 2", q.label)
			}
		}
	}
}

func TestQuickPicksHideWithoutBaseline(t *testing.T) {
	repo, _ := quickRepo(t, 2, "work")
	qs := computeQuickPicks(repo, repo.HeadSnapshot(), 1)
	for _, q := range qs {
		if strings.Contains(q.label, "/") || q.label == "master" || q.label == "main" {
			t.Fatalf("no baseline exists, but quick pick %q was offered", q.label)
		}
	}
	if len(qs) == 0 {
		t.Fatal("HEAD~N picks should still appear without a baseline")
	}
}

func TestQuickPicksFixedKeysAndNoDuplicatePairs(t *testing.T) {
	repo, dir := quickRepo(t, 3, "work")
	// A local master at HEAD~1: AutoBase picks it; its pair is (HEAD~1,
	// working tree) and the last-1 pair is (HEAD~1, HEAD), which stay distinct.
	cmd := exec.Command("git", "update-ref", "refs/heads/master", "HEAD~1")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("update-ref: %v\n%s", err, out)
	}
	repo = git.Open(dir)
	qs := computeQuickPicks(repo, repo.HeadSnapshot(), 1)
	seen := map[[2]string]bool{}
	for _, q := range qs {
		key := [2]string{q.source.Rev(), q.target.Rev()}
		if seen[key] {
			t.Fatalf("duplicate quick pick %q (%v)", q.label, key)
		}
		seen[key] = true
	}
	if len(qs) != 2 { // baseline + last 1
		t.Fatalf("got %v", quickLabels(qs))
	}
	if qs[0].key != 1 || qs[1].key != 2 {
		t.Fatalf("keys = %d %d, want fixed 1 2", qs[0].key, qs[1].key)
	}
	if qs[0].label != "master" || qs[1].label != "last 1" {
		t.Fatalf("labels = %v, want master + last 1", quickLabels(qs))
	}
	// With only one commit the last-n button is hidden; if a baseline exists
	// it keeps key 1 and does not shift.
	short, sdir := quickRepo(t, 1, "work")
	cmd = exec.Command("git", "update-ref", "refs/heads/master", "HEAD")
	cmd.Dir = sdir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("update-ref master: %v\n%s", err, out)
	}
	short = git.Open(sdir)
	qs = computeQuickPicks(short, short.HeadSnapshot(), 1)
	if len(qs) != 1 || qs[0].key != 1 || qs[0].label != "master" {
		t.Fatalf("single-commit quick picks = %+v, want only baseline key 1", qs)
	}
}

func newQuickModel(t *testing.T, n int) model {
	t.Helper()
	repo, dir := quickRepo(t, n, "work")
	// Give AutoBase a local master at the tip so the baseline button exists;
	// its pair (master→working tree) is distinct from last N (HEAD~n..HEAD).
	cmd := exec.Command("git", "update-ref", "refs/heads/master", "HEAD")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("update-ref master: %v\n%s", err, out)
	}
	repo = git.Open(dir)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 120, 30
	return m
}

func TestApplyQuickPickSetsRefsAndReloads(t *testing.T) {
	m := newQuickModel(t, 6)
	m.lastN = 3
	m.refreshQuickPicks()
	// Key 2 opens the n input with the current value selected; Enter applies it.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() || !m.quickNSelected || m.quickN != "3" {
		t.Fatalf("key 2 should open the n input selected at 3: edit=%v sel=%v n=%q", m.headerEditing(), m.quickNSelected, m.quickN)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.headerEditing() {
		t.Fatal("enter should close the n input")
	}
	if cmd == nil {
		t.Fatal("enter should return a reload command")
	}
	if m.source.Branch != "work" || m.source.Behind != 3 {
		t.Fatalf("source = %+v, want work behind 3", m.source)
	}
	if m.target.Branch != "work" || m.target.Behind != 0 {
		t.Fatalf("target = %+v, want work at tip", m.target)
	}
	m = runCmd(m, cmd)
	if m.reloading {
		t.Fatal("reload should finish")
	}
	actives := 0
	for _, q := range m.quick {
		if q.active {
			actives++
			if q.label != "last 3" {
				t.Fatalf("active = %q, want last 3", q.label)
			}
		}
	}
	if actives != 1 {
		t.Fatalf("active entries = %d, want 1", actives)
	}
	chips := stripANSI(m.headerChips())
	if !strings.Contains(chips, "work@") || !strings.Contains(chips, " ~3") {
		t.Fatalf("source chip = %q, want work@hash ~3", chips)
	}
	if strings.Contains(chips, "~0") {
		t.Fatalf("target chip must not show ~0: %q", chips)
	}
	// The target is the clean branch tip, so the chip shows just the branch.
	if !strings.Contains(chips, "→ t ‹work›") {
		t.Fatalf("clean target chip = %q, want → t ‹work›", chips)
	}
}

func TestQuickNInputDefaultsAndCancel(t *testing.T) {
	m := newQuickModel(t, 6)
	// Pressing 2 opens the input with the current value selected.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() || !m.quickNSelected || m.quickN != "1" {
		t.Fatalf("key 2 should open the n input: edit=%v sel=%v n=%q", m.headerEditing(), m.quickNSelected, m.quickN)
	}
	plain := stripANSI(strings.Split(m.View(), "\n")[0])
	if !strings.Contains(plain, "² last 1") || strings.Contains(plain, "▏") {
		t.Fatalf("quick bar in edit mode = %q, want ² last 1 without cursor glyph", plain)
	}
	if !strings.Contains(strings.Split(m.View(), "\n")[0], "\x1b[48;5;"+m.theme.SelBg+"m") {
		t.Fatal("selected value should carry the SelBg background")
	}
	// Esc cancels without changing refs.
	before := m.source
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.headerEditing() || m.quickN != "" || m.source != before {
		t.Fatalf("esc should cancel: edit=%v n=%q source=%+v", m.headerEditing(), m.quickN, m.source)
	}
	// Backspacing past the value leaves an empty input showing the dim default;
	// Enter then applies the default 1.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = nm.(model)
	if m.quickN != "" || m.quickNSelected {
		t.Fatalf("backspace should clear input: n=%q sel=%v", m.quickN, m.quickNSelected)
	}
	plain = stripANSI(strings.Split(m.View(), "\n")[0])
	if !strings.Contains(plain, "² last 1") {
		t.Fatalf("empty input should show dimmed default placeholder: %q", plain)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.source.Behind != 1 {
		t.Fatalf("empty input should default to 1, behind=%d", m.source.Behind)
	}
	if cmd == nil {
		t.Fatal("empty enter should apply last 1")
	}
	m = runCmd(m, cmd)
	if m.lastN != 1 {
		t.Fatalf("lastN = %d, want 1", m.lastN)
	}
}

func TestQuickNInputRejectsTooLarge(t *testing.T) {
	m := newQuickModel(t, 3)
	// Ensure the last-n entry exists (one may be missing if no baseline and
	// dedup, but with 3 commits it is present).
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() {
		t.Fatalf("key 2 should open n input; quick=%v", quickLabels(m.quick))
	}
	for _, r := range []rune("99") {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd != nil {
		t.Fatal("out-of-range n must not reload")
	}
	if !strings.Contains(m.notice, "only 3 commits") {
		t.Fatalf("notice = %q, want history count message", m.notice)
	}
}

func TestQuickBarRenderedAndZonesMatch(t *testing.T) {
	m := newQuickModel(t, 6)
	plain := stripANSI(m.View())
	lines := strings.Split(plain, "\n")
	// The header row (screen line 0) carries title, quick block and ref chips.
	barLine := lines[0]
	if !strings.Contains(barLine, "¹ ") {
		t.Fatalf("quick block not on header row: %q", barLine)
	}
	if !strings.Contains(barLine, "² last 1") {
		t.Fatalf("default last 1 missing: %q", barLine)
	}
	if strings.Contains(barLine, "³") {
		t.Fatalf("third quick button must be gone: %q", barLine)
	}
	if !strings.Contains(barLine, "‹") {
		t.Fatalf("ref chips missing from header row: %q", barLine)
	}
	// Project root is the first body line: screen line 2 (header, rule, body).
	if !strings.Contains(lines[2], m.projectName()+"/") {
		t.Fatalf("project root should be first body line: %q", lines[2])
	}
	// Zones must line up with the rendered column ranges (superscripts are
	// measured with vw, not assumed 1 column). Use rendered column positions
	// via widthOf so wcwidth differences on superscripts are normalized.
	zones := m.quickZones()
	if len(zones) != len(m.quick) {
		t.Fatalf("zones = %d, want %d", len(zones), len(m.quick))
	}
	for i, z := range zones {
		want := m.quick[i].keyLabel() + " " + m.quick[i].label
		if z[1]-z[0] != vw(want) {
			t.Errorf("zone %d width %d, want %d (%q)", i, z[1]-z[0], vw(want), want)
		}
		if z[0] < 1 || z[1] > vw(barLine) {
			t.Errorf("zone %d = %v outside header width %d", i, z, vw(barLine))
		}
	}
	// Narrow width: frame height stays fixed and header stays within width.
	m.width = 30
	out := m.View()
	if got := len(strings.Split(out, "\n")); got != m.height {
		t.Fatalf("narrow view has %d lines, want %d", got, m.height)
	}
	if vw(strings.Split(out, "\n")[0]) > m.width {
		t.Fatalf("header overflows narrow width: %d > %d", vw(strings.Split(out, "\n")[0]), m.width)
	}
}

func TestQuickBarActiveStyleAndSharedChrome(t *testing.T) {
	m := newQuickModel(t, 6)
	// The source starts as HEAD, so the baseline may or may not match; only
	// ensure applying last-1 activates exactly that button afterwards.
	m.source = git.Ref{Branch: "unrelated"}
	// Apply the last-1 entry so its button turns active.
	q := m.quickEntry(quickLastN)
	if q == nil || q.source.Rev() == "" {
		t.Fatalf("last 1 entry missing: %v", quickLabels(m.quick))
	}
	m = runCmd(m, m.applyQuickRef(q.source, q.target, q.label))
	bar := strings.Split(m.View(), "\n")[0]
	// Active label is bold white (Body), no underline and no cyan Accent.
	if !strings.Contains(bar, "\x1b[1m\x1b[38;5;252mlast 1") {
		t.Fatalf("active quick label should be bold white: %q", bar)
	}
	quickBlock := bar[strings.Index(bar, "\x1b[1m\x1b[38;5;252m¹"):]
	if i := strings.Index(quickBlock, "\x1b[38;5;240m │ "); i >= 0 {
		quickBlock = quickBlock[:i]
	}
	if strings.Contains(quickBlock, "\x1b[4m") {
		t.Fatalf("active quick label must not be underlined: %q", quickBlock)
	}
	if strings.Contains(quickBlock, "\x1b[38;5;51m") {
		t.Fatalf("quick block must not use cyan Accent: %q", quickBlock)
	}
	// Quick buttons belong to the tree page only: diff, picker and help keep
	// the same header height but show no quick block.
	for _, page := range []page{pageDiff, pagePicker} {
		m.cur = page
		if page == pageDiff {
			m.diffLines = []string{"a"}
			m.diffPlain = []string{"a"}
		}
		got := strings.Split(stripANSI(m.View()), "\n")
		if len(got) != m.height {
			t.Fatalf("page %v height %d, want %d", page, len(got), m.height)
		}
		if strings.Contains(got[0], "¹ ") {
			t.Fatalf("page %v should not show quick buttons: %q", page, got[0])
		}
	}
	m.cur = pageTree
	m.showHelp = true
	help := strings.Split(stripANSI(m.View()), "\n")
	if strings.Contains(help[0], "¹ ") {
		t.Fatalf("help page should not show quick buttons: %q", help[0])
	}
}

func TestQuickBarDigitKeysTreeOnly(t *testing.T) {
	m := newQuickModel(t, 6)
	// Tree: 2 opens the last-n input; Enter applies HEAD~1..HEAD.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() {
		t.Fatal("tree key 2 should open n input")
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.source.Behind != 1 || cmd == nil {
		t.Fatalf("tree key 2 enter: source=%+v cmd=%v", m.source, cmd)
	}
	m = runCmd(m, cmd)
	// Diff: digits do nothing to the quick bar.
	m.cur = pageDiff
	m.diffLines = []string{"a"}
	m.diffPlain = []string{"a"}
	prev := m.source
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if m.source != prev || cmd != nil {
		t.Fatalf("digit on diff must not apply quick: %+v cmd=%v", m.source, cmd)
	}
	// Picker: digits are not quick triggers (search mode keeps them in the
	// query; outside search they are unbound).
	nm, cmd = m.openPicker(targetSource)
	m = nm.(model)
	m = runCmd(m, cmd)
	m.picker.searching = true
	m.picker.filter = ""
	prev = m.source
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m = nm.(model)
	if m.picker.filter != "1" || m.source != prev {
		t.Fatalf("picker search: filter=%q source=%+v", m.picker.filter, m.source)
	}
	// Help: digits pass through as scrolling, never apply quick.
	m.cur = pageTree
	m.showHelp = true
	prev = m.source
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if m.source != prev {
		t.Fatalf("help digit changed source: %+v", m.source)
	}
	// Out-of-range digit is a no-op on tree too.
	m.showHelp = false
	prev = m.source
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'9'}})
	m = nm.(model)
	if m.source != prev || cmd != nil {
		t.Fatalf("digit 9 changed state: %+v cmd=%v", m.source, cmd)
	}
}

func TestQuickBarMouseClickAndHover(t *testing.T) {
	m := newQuickModel(t, 6)
	zones := m.quickZones()
	// Quick buttons live on header row Y=0, to the left of the ref chips.
	z := zones[1]
	var cmd tea.Cmd
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: z[0] + 1, Y: 0})
	m = nm.(model)
	if !m.headerEditing() {
		t.Fatal("single click on 2 should open the n input, not apply")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	zones = m.quickZones()
	// Clicking the gap between buttons does nothing.
	before := m.source
	gapX := zones[0][1] + 1
	if gapX >= zones[1][0] {
		gapX = zones[1][0] - 1
	}
	nm, cmd = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: gapX, Y: 0})
	m = nm.(model)
	if m.source != before || cmd != nil {
		t.Fatalf("click in gap changed state: %+v", m.source)
	}
	// Hovering a button sets hoverQuick and brightens to Body.
	z = m.quickZones()[1]
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: z[0] + 1, Y: 0})
	m = nm.(model)
	if m.hoverQuick != 2 {
		t.Fatalf("hoverQuick = %d, want 2", m.hoverQuick)
	}
	// Double-click on button 2 directly applies the current last-n value.
	zones = m.quickZones()
	z2 := zones[1]
	for i := 0; i < 2; i++ {
		nm, cmd = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: z2[0] + 1, Y: 0})
		m = nm.(model)
		if i == 1 {
			if m.headerEditing() {
				t.Fatal("double-click should apply without leaving edit mode open")
			}
			if cmd == nil || m.source.Behind != 1 {
				t.Fatalf("double-click apply: behind=%d cmd=%v", m.source.Behind, cmd != nil)
			}
		}
	}
	m = runCmd(m, cmd)
	// Other pages have no quick buttons: zones are empty and header clicks do
	// not apply anything.
	m = newQuickModel(t, 6)
	m.cur = pageDiff
	m.diffLines = []string{"a"}
	m.diffPlain = []string{"a"}
	if zones := m.quickZones(); len(zones) != 0 {
		t.Fatalf("diff quickZones = %v, want none", zones)
	}
	prev := m.source
	nm, cmd = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 70, Y: 0})
	m = nm.(model)
	if m.source != prev || cmd != nil {
		t.Fatalf("diff header click changed source: %+v", m.source)
	}
}

func TestHelpMentionsQuickBar(t *testing.T) {
	m := testModel(0)
	help := stripANSI(strings.Join(m.helpLines(), "\n"))
	if !strings.Contains(help, "header") || !strings.Contains(help, "¹ ²") {
		t.Fatalf("help should document the quick bar:\n%s", help)
	}
	if strings.Contains(help, "¹ ² ³") {
		t.Fatalf("help must not document a third quick button:\n%s", help)
	}
}

func TestHeaderNarrowFallbackOrder(t *testing.T) {
	m := newQuickModel(t, 6)
	m.source = git.Ref{Branch: "work"}
	// Wide: all three quick buttons, chips, and title are present.
	m.width = 120
	hdr := stripANSI(strings.Split(m.View(), "\n")[0])
	for _, s := range []string{"¹ ", "² ", "‹", "tree"} {
		if !strings.Contains(hdr, s) {
			t.Fatalf("wide header missing %q: %q", s, hdr)
		}
	}
	// Medium: rightmost quick buttons go first, leftmost stays.
	var seenFull, seenPartial, seenNone, seenClip bool
	for w := 120; w >= 20; w-- {
		m.width = w
		hl := m.computeHeader(m.headerTitle())
		quick := stripANSI(hl.quick)
		switch {
		case hl.shown == len(m.quick):
			seenFull = true
		case hl.shown > 0 && hl.shown < len(m.quick):
			seenPartial = true
			// Dropped buttons must be the rightmost ones.
			if !strings.Contains(quick, "¹") || strings.Contains(quick, "²") {
				t.Fatalf("w=%d partial quick %q should drop from the right", w, quick)
			}
		default:
			seenNone = true
			hdr := stripANSI(strings.Split(m.View(), "\n")[0])
			if !strings.Contains(hdr, "‹") {
				t.Fatalf("w=%d chips must stay when quick block is hidden: %q", w, hdr)
			}
			// Only after the quick block is gone does the title clip.
			if strings.Contains(hdr, "…") && w > 40 {
				// title length varies; clipping happens only once it no longer fits
			}
			if !strings.Contains(hdr, "tree") && !strings.Contains(hdr, "…") && w > 40 {
				t.Fatalf("w=%d title vanished before clipping: %q", w, hdr)
			}
			seenClip = strings.Contains(hdr, "…") || seenClip
		}
		if got := len(strings.Split(m.View(), "\n")); got != m.height {
			t.Fatalf("w=%d height %d, want %d", w, got, m.height)
		}
	}
	if !seenFull || !seenPartial || !seenNone || !seenClip {
		t.Fatalf("fallback stages not all observed: full=%v partial=%v none=%v clip=%v",
			seenFull, seenPartial, seenNone, seenClip)
	}
}

func TestQuickNInputBlursOnOutsideClick(t *testing.T) {
	m := newQuickModel(t, 6)
	// Start editing n on the last-1 button, then type 2 (not confirmed).
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() || m.quickN != "2" || m.quickNSelected {
		t.Fatalf("edit=%v n=%q sel=%v, want editing unselected 2", m.headerEditing(), m.quickN, m.quickNSelected)
	}
	// Click outside the quick block (a body row) blurs the input without
	// applying anything.
	before := m.source
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: 6})
	m = nm.(model)
	if m.headerEditing() || m.quickN != "" {
		t.Fatalf("outside click should blur input: edit=%v n=%q", m.headerEditing(), m.quickN)
	}
	if m.source != before || cmd != nil {
		t.Fatalf("outside click must not apply: %+v cmd=%v", m.source, cmd)
	}
	// Pressing 2 again starts fresh at the selected current value, not "last 2".
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() || m.quickN != "1" || !m.quickNSelected {
		t.Fatalf("re-open should reselect current value: edit=%v n=%q sel=%v", m.headerEditing(), m.quickN, m.quickNSelected)
	}
	plain := stripANSI(strings.Split(m.View(), "\n")[0])
	if !strings.Contains(plain, "² last 1") {
		t.Fatalf("header in edit mode = %q, want ² last 1", plain)
	}
	// Typing 3 now applies last 3 (not last 23/32).
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = nm.(model)
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil || m.source.Behind != 3 {
		t.Fatalf("after blur+reopen: source behind=%d cmd=%v", m.source.Behind, cmd != nil)
	}
}

func TestQuickNInputClickOtherQuickButtonAppliesIt(t *testing.T) {
	m := newQuickModel(t, 6)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = nm.(model)
	// Click button 1 while editing: the edit is cancelled and 1 applies.
	zones := m.quickZones()
	z := zones[0]
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: z[0] + 1, Y: 0})
	m = nm.(model)
	if m.headerEditing() || m.quickN != "" {
		t.Fatalf("editing button click should blur input: edit=%v n=%q", m.headerEditing(), m.quickN)
	}
	if cmd == nil {
		t.Fatal("button 1 should apply")
	}
}

func TestHeaderInputBlursOnOtherKeyAndPageSwitch(t *testing.T) {
	m := newQuickModel(t, 6)
	// Open the n input and type 4.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}})
	m = nm.(model)
	// An unrelated key (a toggles low-attention files) blurs the input and
	// still acts on the page.
	beforeShowAll := m.showAll
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	if m.headerEditing() || m.quickN != "" {
		t.Fatalf("unrelated key should blur: n=%q", m.quickN)
	}
	if m.showAll == beforeShowAll {
		t.Fatalf("unrelated key should still reach the page")
	}
	// Re-open starts selected and applies 2, not 42.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil || m.source.Behind != 2 {
		t.Fatalf("after blur: behind=%d cmd=%v", m.source.Behind, cmd != nil)
	}
	// Opening the picker while editing clears the mode.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() {
		t.Fatal("expected editing")
	}
	nm, _ = m.openPicker(targetSource)
	m = nm.(model)
	if m.headerEditing() {
		t.Fatal("opening picker must clear header input")
	}
}

func TestQuickNInvalidKeepsInputAndLastN(t *testing.T) {
	m := newQuickModel(t, 3)
	m.lastN = 1
	m.refreshQuickPicks()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	// The first digit replaces the selected value, the second appends.
	for _, r := range []rune("99") {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	if m.quickN != "99" {
		t.Fatalf("n=%q, want 99 after overwrite+append", m.quickN)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd != nil {
		t.Fatal("invalid n must not reload")
	}
	// Input stays open so the user can correct it.
	if !m.headerEditing() || m.quickN != "99" {
		t.Fatalf("invalid n should keep input open: edit=%v n=%q", m.headerEditing(), m.quickN)
	}
	// lastN is untouched and the editable action survives reload.
	if m.lastN != 1 {
		t.Fatalf("lastN = %d, want 1", m.lastN)
	}
	m.refreshQuickPicks()
	if m.quickEntry(quickLastN) == nil || m.quickEntry(quickLastN).source.Rev() == "" {
		t.Fatalf("last-n action lost after invalid n: %v", quickLabels(m.quick))
	}
	// Backspace twice clears the input (placeholder default), then type 2.
	for i := 0; i < 2; i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
		m = nm.(model)
	}
	if m.quickN != "" {
		t.Fatalf("backspace should empty input: n=%q", m.quickN)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.headerEditing() {
		t.Fatal("valid enter should close input")
	}
	if cmd == nil || m.source.Behind != 2 {
		t.Fatalf("after correction: behind=%d cmd=%v", m.source.Behind, cmd != nil)
	}
}

// TestQuickPicksRefreshQueriesHeadOnce guards that one refresh reads the HEAD
// snapshot once (branch, hash+short, count) and does not ask those questions
// per quick button.
func TestQuickPicksRefreshQueriesHeadOnce(t *testing.T) {
	repo, _ := quickRepo(t, 6, "work")
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 120, 30
	var headCalls []string
	repo.OnCommand = func(args []string) {
		line := strings.Join(args, " ")
		switch {
		case line == "rev-parse --abbrev-ref HEAD",
			line == "rev-list --count HEAD",
			strings.HasPrefix(line, "log -1 "):
			headCalls = append(headCalls, line)
		}
	}
	m.refreshQuickPicks()
	// One snapshot reads HEAD in three calls (branch, log -1 hash/short,
	// count); a per-button repeat would push this above three.
	if len(headCalls) != 3 {
		t.Fatalf("refresh started %d HEAD queries %v, want exactly 3 (one snapshot)", len(headCalls), headCalls)
	}
	repo.OnCommand = nil
}
