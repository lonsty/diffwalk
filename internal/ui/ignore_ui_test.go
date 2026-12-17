package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

func writeUserIgnore(t *testing.T, body string) string {
	t.Helper()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	p := filepath.Join(xdg, "diffwalk", "ignore")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestModelLoadsCustomIgnoreRules(t *testing.T) {
	writeUserIgnore(t, "*.md\n") // replaces the built-in defaults
	_, m := newModelRepo(t)
	dir := m.repo.Dir
	for name, body := range map[string]string{
		"go.sum":    "sum\n",
		"README.md": "readme\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	byPath := map[string]diff.FileEntry{}
	for _, f := range m.files {
		byPath[f.Path] = f
	}
	if !byPath["README.md"].LowAttention {
		t.Fatalf("README.md should match the user rule *.md: %+v", byPath["README.md"])
	}
	if byPath["go.sum"].LowAttention {
		t.Fatalf("go.sum should NOT be low-attention when the user config replaces defaults: %+v", byPath["go.sum"])
	}
	// The tree hides README.md by default and shows it after "a".
	plain := stripANSI(m.View())
	if strings.Contains(plain, "README.md") {
		t.Fatalf("low-attention file should be hidden by default:\n%s", plain)
	}
}

func TestModelIgnoreConfigUnreadableShowsError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	p := diff.IgnoreConfigPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("*.md\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	_, m := newModelRepo(t)
	if m.ignoreErr == "" {
		t.Fatal("unreadable ignore config should set ignoreErr")
	}
	if m.ignore == nil || !m.ignore.Match("go.sum") {
		t.Fatal("unreadable config should still fall back to the built-in defaults")
	}
	plain := stripANSI(m.View())
	if !strings.Contains(plain, "ignore config") {
		t.Fatalf("tree view should show the ignore config error:\n%s", plain)
	}
}

func TestGenerateIgnoreConfigOnDemand(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	_, m := newModelRepo(t)
	if _, err := os.Stat(diff.IgnoreConfigPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("config must not be auto-created: %v", err)
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if _, err := os.Stat(diff.IgnoreConfigPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("first i must only arm the confirmation, not write the config: %v", err)
	}
	if !strings.Contains(stripANSI(m.View()), "write default ignore config?") {
		t.Fatalf("status bar should show the ignore config confirmation prompt:\n%s", stripANSI(m.View()))
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	data, err := os.ReadFile(diff.IgnoreConfigPath())
	if err != nil {
		t.Fatalf("second i should create the default config: %v", err)
	}
	if !strings.Contains(string(data), "# diffwalk ignore rules") {
		t.Fatalf("generated config missing header:\n%s", data)
	}
	if !strings.Contains(m.notice, "written") {
		t.Fatalf("notice = %q, want it to mention the written path", m.notice)
	}
	if plain := stripANSI(m.View()); !strings.Contains(plain, "ignore rules written") {
		t.Fatalf("tree view should show the notice:\n%s", plain)
	}

	// User edits the file; a double press must keep it and say so.
	if err := os.WriteFile(diff.IgnoreConfigPath(), []byte("*.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !strings.Contains(m.notice, "already exist") {
		t.Fatalf("second press notice = %q, want already exist", m.notice)
	}
	data, _ = os.ReadFile(diff.IgnoreConfigPath())
	if string(data) != "*.md\n" {
		t.Fatalf("existing config was overwritten: %q", data)
	}
	// The next key clears the notice.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.notice != "" {
		t.Fatalf("notice should clear on the next key: %q", m.notice)
	}
}

func TestGenerateIgnoreConfigError(t *testing.T) {
	// Point XDG_CONFIG_HOME at a regular file so creating the directory fails.
	xdg := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(xdg, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", xdg)
	_, m := newModelRepo(t)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !strings.Contains(m.notice, "could not write") {
		t.Fatalf("notice = %q, want an error notice", m.notice)
	}
}

func TestGenerateIgnoreConfigConfirmCancel(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	_, m := newModelRepo(t)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if m.pendingConfirm != confirmIgnoreConfig {
		t.Fatalf("pendingConfirm = %v, want confirmIgnoreConfig", m.pendingConfirm)
	}
	// Any other key cancels without writing and is consumed.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if _, err := os.Stat(diff.IgnoreConfigPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cancel must not create the config: %v", err)
	}
	if !strings.Contains(m.notice, "cancelled") {
		t.Fatalf("notice = %q, want cancellation notice", m.notice)
	}
	if m.cursor != 0 {
		t.Fatalf("cancelling key must be consumed, cursor moved to %d", m.cursor)
	}
	// After cancelling, i arms again and can be confirmed.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if _, err := os.Stat(diff.IgnoreConfigPath()); err != nil {
		t.Fatalf("confirmed i should create the config: %v", err)
	}
}

func TestHelpMentionsLowAttentionAndGenerate(t *testing.T) {
	m := testModel(0)
	help := stripANSI(strings.Join(m.helpLines(), "\n"))
	if !strings.Contains(help, "low-attention") || !strings.Contains(help, "generate default ignore config") {
		t.Fatalf("help should document low-attention files and i:\n%s", help)
	}
}
