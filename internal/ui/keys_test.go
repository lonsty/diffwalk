package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// fakeUnknownCSI mirrors bubbletea's unexported unknownCSISequenceMsg: a named
// byte-slice type carrying the raw escape sequence.
type fakeUnknownCSI []byte

func (f fakeUnknownCSI) String() string { return "?CSI?" }

func TestDecodeExtraKeyShiftEnter(t *testing.T) {
	// kitty keyboard protocol: CSI 13 ; 2 u (Enter with Shift).
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[13;2u")); !ok || !isShiftEnterMsg(k) {
		t.Fatalf("CSI 13;2u: ok=%v key=%+v", ok, k)
	}
	// xterm modifyOtherKeys: CSI 27 ; 2 ; 13 ~.
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[27;2;13~")); !ok || !isShiftEnterMsg(k) {
		t.Fatalf("modifyOtherKeys: ok=%v key=%+v", ok, k)
	}
	// Plain Enter in CSI-u form is still Enter, not Shift+Enter.
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[13;1u")); !ok || k.Type != tea.KeyEnter || k.Alt {
		t.Fatalf("CSI 13;1u: ok=%v key=%+v", ok, k)
	}
}

func TestDecodeExtraKeyModifiers(t *testing.T) {
	// Ctrl+C via CSI-u quits (maps to KeyCtrlC).
	k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[99;5u"))
	if !ok || k.Type != tea.KeyCtrlC {
		t.Fatalf("ctrl+c CSI-u: ok=%v key=%+v", ok, k)
	}
	// Shift+A uses the associated text field (65).
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[97;2;65u")); !ok || string(k.Runes) != "A" {
		t.Fatalf("shift+a: ok=%v key=%+v", ok, k)
	}
	// Ctrl+Shift+Z (CSI-u "122;6u") is redo, encoded as KeyCtrlZ with Alt.
	kz, ok := decodeExtraKey(fakeUnknownCSI("\x1b[122;6u"))
	if !ok || kz.Type != tea.KeyCtrlZ || !kz.Alt {
		t.Fatalf("ctrl+shift+z CSI-u: ok=%v key=%+v", ok, kz)
	}
	// Plain Ctrl+Z stays KeyCtrlZ without Alt.
	kz, ok = decodeExtraKey(fakeUnknownCSI("\x1b[122;5u"))
	if !ok || kz.Type != tea.KeyCtrlZ || kz.Alt {
		t.Fatalf("ctrl+z CSI-u: ok=%v key=%+v", ok, kz)
	}
	// Ctrl+Alt+Z and Ctrl+Alt+Shift+Z must stay plain undo, never redo.
	for _, seq := range []string{"\x1b[122;7u", "\x1b[122;8u"} {
		if k, ok := decodeExtraKey(fakeUnknownCSI(seq)); !ok || k.Type != tea.KeyCtrlZ || k.Alt {
			t.Fatalf("%q should decode to plain KeyCtrlZ: ok=%v key=%+v", seq, ok, k)
		}
	}
	// xterm modifyOtherKeys form of Ctrl+Shift+Z (keycode 122 and 90).
	for _, seq := range []string{"\x1b[27;6;122~", "\x1b[27;6;90~"} {
		if k, ok := decodeExtraKey(fakeUnknownCSI(seq)); !ok || k.Type != tea.KeyCtrlZ || !k.Alt {
			t.Fatalf("%q modifyOtherKeys redo: ok=%v key=%+v", seq, ok, k)
		}
	}
	// Esc via CSI-u.
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[27u")); !ok || k.Type != tea.KeyEsc {
		t.Fatalf("esc: ok=%v key=%+v", ok, k)
	}
	// Shift+Tab.
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[9;2u")); !ok || k.Type != tea.KeyShiftTab {
		t.Fatalf("shift+tab: ok=%v key=%+v", ok, k)
	}
	// A normal KeyMsg or MouseMsg is not an unknown CSI sequence.
	if _, ok := decodeExtraKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}); ok {
		t.Fatal("normal KeyMsg must not be decoded as a CSI sequence")
	}
	if _, ok := decodeExtraKey(tea.MouseMsg{}); ok {
		t.Fatal("MouseMsg must not be decoded as a CSI sequence")
	}
	// Ctrl+Left via CSI-u functional code and via xterm tilde/arrow forms.
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[57417;5u")); !ok || k.Type != tea.KeyCtrlLeft {
		t.Fatalf("ctrl+left CSI-u: ok=%v key=%+v", ok, k)
	}
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[1;5D")); ok && k.Type != tea.KeyCtrlLeft {
		t.Fatalf("ctrl+left legacy: ok=%v key=%+v", ok, k)
	}
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[3;5~")); !ok || k.Type != tea.KeyDelete || !k.Alt {
		t.Fatalf("ctrl+delete tilde: ok=%v key=%+v", ok, k)
	}
	if k, ok := decodeExtraKey(fakeUnknownCSI("\x1b[127;5u")); !ok || k.Type != tea.KeyBackspace || !k.Alt {
		t.Fatalf("ctrl+backspace CSI-u: ok=%v key=%+v", ok, k)
	}
}

func TestShiftEnterInEditorViaCSI(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	m = nm.(model)
	// A decoded CSI Shift+Enter inserts a newline and keeps the editor open.
	nm, _ = m.Update(fakeUnknownCSI("\x1b[13;2u"))
	m = nm.(model)
	if !m.editor.open || len(m.editor.lines) != 2 {
		t.Fatalf("shift+enter should insert a newline: open=%v lines=%q", m.editor.open, m.editor.lines)
	}
	// Ctrl+C decoded from CSI-u still quits; on a modified editor the first
	// press arms the quit confirmation and the second quits.
	nm, cmd := m.Update(fakeUnknownCSI("\x1b[99;5u"))
	m = nm.(model)
	if cmd != nil || !m.editor.confirmQuit {
		t.Fatalf("first ctrl+c CSI-u on a dirty editor should arm confirmation: cmd=%v confirm=%v", cmd != nil, m.editor.confirmQuit)
	}
	_, cmd = m.Update(fakeUnknownCSI("\x1b[99;5u"))
	if cmd == nil {
		t.Fatal("second ctrl+c CSI-u in editor should quit")
	}
}
