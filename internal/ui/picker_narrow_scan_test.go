package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestPickerNarrowWidthDoesNotPanic guards that the ref picker renders at
// very narrow widths without negative column widths or a panic.
func TestPickerNarrowWidthDoesNotPanic(t *testing.T) {
	for _, w := range []int{1, 5, 10, 20, 24, 25, 30} {
		m := openPickerModel(t)
		m.width, m.height = w, 12
		lw, rw := m.pickerColumns()
		if lw < 0 || rw < 0 {
			t.Fatalf("w=%d: negative column widths left=%d right=%d", w, lw, rw)
		}
		if lw > max(0, w-3) {
			t.Fatalf("w=%d: leftW=%d exceeds width-3", w, lw)
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("w=%d: viewPicker panicked: %v", w, r)
				}
			}()
			out := m.View()
			if got := len(strings.Split(out, "\n")); got != m.height {
				t.Fatalf("w=%d: view has %d lines, want %d", w, got, m.height)
			}
		}()
	}
}

// TestRepoPickerInitShowsScanningState guards that the initial scan started
// by Init marks the page as loading: the footer shows the scanning status and
// the body does not flash the "no repositories found" empty state before the
// scan result arrives.
func TestRepoPickerInitShowsScanningState(t *testing.T) {
	root := t.TempDir()
	m := NewRepoPicker(root, DefaultOptions())
	m.width, m.height = 80, 20
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("Init should return the scan command")
	}
	if !m.rps.loading {
		t.Fatal("Init should mark the repo scan as loading")
	}
	out := m.View()
	foot := footerOf(m)
	if !strings.Contains(foot, "scanning repositories…") {
		t.Fatalf("footer should show scanning status: %q", foot)
	}
	body := stripANSI(out)
	if strings.Contains(body, "no repositories found") {
		t.Fatalf("body must not show the empty state while scanning:\n%s", body)
	}
	// Completing the scan clears loading and shows the empty state (temp dir
	// has no repositories).
	nm, _ := m.Update(cmd())
	m = nm.(model)
	if m.rps.loading {
		t.Fatal("loading should clear after the scan result")
	}
	if !strings.Contains(stripANSI(m.View()), "no repositories found") {
		t.Fatalf("empty scan should show the empty state:\n%s", stripANSI(m.View()))
	}
}

// TestRepoPickerRescanKeyStillShowsScanning keeps the manual rescan behavior
// covered alongside the initial scan.
func TestRepoPickerRescanKeyStillShowsScanning(t *testing.T) {
	m := NewRepoPicker(t.TempDir(), DefaultOptions())
	m.width, m.height = 80, 20
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if cmd == nil || !m.rps.loading {
		t.Fatalf("r should start a scan: cmd=%v loading=%v", cmd != nil, m.rps.loading)
	}
	if !strings.Contains(footerOf(m), "scanning repositories…") {
		t.Fatalf("rescan footer should show scanning: %q", footerOf(m))
	}
}
