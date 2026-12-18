package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
)

// footerLine returns the last line of a rendered page with ANSI stripped.
func footerLine(out string) string {
	lines := strings.Split(stripANSI(out), "\n")
	return lines[len(lines)-1]
}

// bodyFirstLine returns the first body line (after title and rule) with ANSI
// stripped.
func bodyFirstLine(out string) string {
	lines := strings.Split(stripANSI(out), "\n")
	if len(lines) < 3 {
		return ""
	}
	return lines[2]
}

func TestStatusBarShowsErrorsInFooterNotBody(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 80, 20
	base := bodyFirstLine(m.View())

	// Reload error: shown in the footer, body stays put.
	nm, _ := m.Update(reloadMsg{gen: m.reloadGen, err: errors.New("boom")})
	m = nm.(model)
	if m.treePrefixLines() != 1 {
		t.Fatalf("treePrefixLines = %d, want 1", m.treePrefixLines())
	}
	out := m.View()
	if !strings.Contains(footerLine(out), "git failed: boom") {
		t.Fatalf("footer should show the reload error: %q", footerLine(out))
	}
	if strings.Contains(bodyFirstLine(out), "git failed") {
		t.Fatalf("body must not contain the error line: %q", bodyFirstLine(out))
	}
	if bodyFirstLine(out) != base {
		t.Fatalf("reload error shifted the body: %q -> %q", base, bodyFirstLine(out))
	}

	// Ignore config error: footer too.
	nm, _ = m.Update(reloadMsg{gen: m.reloadGen, files: m.files})
	m = nm.(model)
	m.ignoreErr = "permission denied"
	out = m.View()
	if !strings.Contains(footerLine(out), "ignore config: permission denied") {
		t.Fatalf("footer should show the ignore error: %q", footerLine(out))
	}
	if bodyFirstLine(out) != base {
		t.Fatalf("ignore error shifted the body")
	}

	// Reloading indicator: footer.
	m.ignoreErr = ""
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if !m.reloading {
		t.Fatal("reload should set reloading")
	}
	out = m.View()
	if !strings.Contains(footerLine(out), "reloading…") {
		t.Fatalf("footer should show reloading: %q", footerLine(out))
	}
	if bodyFirstLine(out) != base {
		t.Fatalf("reloading shifted the body: %q", bodyFirstLine(out))
	}
}

func TestStatusBarDiffRenderingAndNotice(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 80, 20
	m.diffLoading = true
	out := m.View()
	foot := footerLine(out)
	if !strings.Contains(foot, "rendering…") {
		t.Fatalf("footer should show rendering…: %q", foot)
	}
	if strings.Contains(foot, "i comment") {
		t.Fatalf("hint should yield to the status message: %q", foot)
	}
	if !strings.Contains(foot, "1/5") {
		t.Fatalf("status bar should keep the position tail: %q", foot)
	}
	m.diffLoading = false
	if foot := footerLine(m.View()); !strings.Contains(foot, "i comment") {
		t.Fatalf("idle footer should show the hint: %q", foot)
	}
}

func TestStatusBarRepoAndClaudeFeedback(t *testing.T) {
	m := NewRepoPicker("/no/such/dir-for-diffwalk-test", DefaultOptions())
	m.width, m.height = 80, 20
	m = runCmd(m, m.Init())
	out := m.View()
	if !strings.Contains(footerLine(out), "scan failed") {
		t.Fatalf("repo footer should show scan failed: %q", footerLine(out))
	}
	if strings.Contains(bodyFirstLine(out), "scan failed") {
		t.Fatalf("repo body must not contain scan failed: %q", bodyFirstLine(out))
	}
	if m.repoPrefixLines() != 0 {
		t.Fatalf("repoPrefixLines = %d, want 0", m.repoPrefixLines())
	}

	// Scanning indicator in the footer while a scan is running.
	m2 := NewRepoPicker(t.TempDir(), DefaultOptions())
	m2.width, m2.height = 80, 20
	nm, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m2 = nm.(model)
	if !m2.rps.loading {
		t.Fatal("r should start a scan")
	}
	if !strings.Contains(footerLine(m2.View()), "scanning repositories…") {
		t.Fatalf("repo footer should show scanning: %q", footerLine(m2.View()))
	}

	// Claude session send feedback: sending… then error in the footer.
	cm := claudeTestModel(t)
	cm.width, cm.height = 80, 20
	cm.cur = pageClaude
	cm.prevPage = pageDiff
	cm.claudePage.discover = func(string) []claude.Session {
		return []claude.Session{{PID: 1, SessionID: "a", Name: "s", CWD: cm.repo.Dir, Status: "idle", Socket: "/tmp/a.sock", Token: "t"}}
	}
	nm2, _ := cm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	cm = nm2.(model)
	cm.claudePage.sending = true
	if !strings.Contains(footerLine(cm.View()), "sending…") {
		t.Fatalf("claude footer should show sending…: %q", footerLine(cm.View()))
	}
	cm.claudePage.sending = false
	cm.claudePage.err = "no comments to send"
	out = cm.View()
	if !strings.Contains(footerLine(out), "no comments to send") {
		t.Fatalf("claude footer should show the error: %q", footerLine(out))
	}
	if strings.Contains(bodyFirstLine(out), "no comments to send") {
		t.Fatalf("claude body must not contain the error: %q", bodyFirstLine(out))
	}
}

func TestNoticeAutoExpires(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 80, 20
	m.setNotice("first")
	gen1 := m.noticeGen
	if m.notice != "first" {
		t.Fatalf("notice = %q", m.notice)
	}
	// A stale expiry message for an older generation does nothing.
	nm, _ := m.Update(noticeExpiredMsg{gen: gen1 - 1})
	m = nm.(model)
	if m.notice != "first" {
		t.Fatalf("stale expiry cleared the notice: %q", m.notice)
	}
	// The matching generation clears it and restores the hint.
	nm, _ = m.Update(noticeExpiredMsg{gen: gen1})
	m = nm.(model)
	if m.notice != "" {
		t.Fatalf("expiry did not clear the notice: %q", m.notice)
	}
	if !strings.Contains(footerLine(m.View()), "move") {
		t.Fatalf("footer should show the hint after expiry: %q", footerLine(m.View()))
	}

	// A new notice resets the timer: the previous generation is ignored.
	m.setNotice("second")
	gen2 := m.noticeGen
	if gen2 <= gen1 {
		t.Fatalf("noticeGen did not advance: %d -> %d", gen1, gen2)
	}
	nm, _ = m.Update(noticeExpiredMsg{gen: gen1})
	m = nm.(model)
	if m.notice != "second" {
		t.Fatalf("old generation cleared the newer notice: %q", m.notice)
	}
	nm, _ = m.Update(noticeExpiredMsg{gen: gen2})
	m = nm.(model)
	if m.notice != "" {
		t.Fatalf("new generation expiry did not clear: %q", m.notice)
	}

	// Pressing a key still clears a notice immediately.
	m.setNotice("third")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.notice != "" {
		t.Fatalf("key should clear the notice: %q", m.notice)
	}
}

func TestNoticeShownInFooterForTemporaryActions(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 80, 20
	// Exporting with no comments sets a notice shown in the status bar.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	m = nm.(model)
	if m.notice == "" {
		t.Fatal("export with no comments should set a notice")
	}
	foot := footerLine(m.View())
	if !strings.Contains(foot, m.notice) {
		t.Fatalf("footer %q should contain notice %q", foot, m.notice)
	}
}
