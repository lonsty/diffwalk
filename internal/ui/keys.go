package ui

import (
	"reflect"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// shiftEnterKeyMsg is the synthetic key message for Shift+Enter. bubbletea
// v1.3 has no KeyShiftEnter, so the editor treats Enter with Alt set as
// Shift+Enter (insert newline) and a plain Enter as save.
func shiftEnterKeyMsg() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyEnter, Alt: true}
}

// isShiftEnterMsg reports whether msg is the synthetic Shift+Enter key.
func isShiftEnterMsg(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyEnter && msg.Alt
}

// decodeExtraKey recognises raw CSI-u (kitty keyboard protocol) and xterm
// modifyOtherKeys reports that bubbletea v1.3 passes through as an opaque
// unknown CSI message. Terminals only emit those reports when the program
// enables the protocol (see KeyboardEnable/KeyboardDisable), so the decoded
// keys are translated back into the tea.KeyMsg forms the rest of the UI
// already understands. It returns the decoded key and true when the message
// was one of these sequences.
//
// Supported forms:
//   - CSI unicode-key-code[:alt...] ; modifiers[:event] [; text] u
//   - CSI 27 ; modifiers ; keycode ~                      (xterm modifyOtherKeys)
func decodeExtraKey(msg tea.Msg) (tea.KeyMsg, bool) {
	raw, ok := rawUnknownCSI(msg)
	if !ok {
		return tea.KeyMsg{}, false
	}
	s := string(raw)
	if len(s) < 4 || s[0] != 0x1b || s[1] != '[' {
		return tea.KeyMsg{}, false
	}
	final := s[len(s)-1]
	params := s[2 : len(s)-1]
	switch final {
	case 'u':
		parts := strings.Split(params, ";")
		if len(parts) == 0 {
			return tea.KeyMsg{}, false
		}
		code, err := strconv.Atoi(strings.SplitN(parts[0], ":", 2)[0])
		if err != nil {
			return tea.KeyMsg{}, false
		}
		mods := 1
		if len(parts) >= 2 {
			if m, err := strconv.Atoi(strings.SplitN(parts[1], ":", 2)[0]); err == nil {
				mods = m
			}
		}
		var text string
		if len(parts) >= 3 && parts[2] != "" {
			text = decodeCSIUText(parts[2])
		}
		return keyFromCSI(code, mods, text)
	case '~':
		parts := strings.Split(params, ";")
		if len(parts) < 1 {
			return tea.KeyMsg{}, false
		}
		if parts[0] == "27" {
			// CSI 27 ; modifiers ; keycode ~ (modifyOtherKeys)
			if len(parts) < 3 {
				return tea.KeyMsg{}, false
			}
			mods, err := strconv.Atoi(strings.SplitN(parts[1], ":", 2)[0])
			if err != nil {
				return tea.KeyMsg{}, false
			}
			code, err := strconv.Atoi(parts[2])
			if err != nil {
				return tea.KeyMsg{}, false
			}
			return keyFromCSI(code, mods, "")
		}
		// Standard xterm tilde keys with modifiers: CSI key ; modifiers ~
		keynum, err := strconv.Atoi(parts[0])
		if err != nil {
			return tea.KeyMsg{}, false
		}
		mods := 1
		if len(parts) >= 2 {
			if m, err := strconv.Atoi(strings.SplitN(parts[1], ":", 2)[0]); err == nil {
				mods = m
			}
		}
		return keyFromTilde(keynum, mods)
	}
	return tea.KeyMsg{}, false
}

// splitMods decodes a kitty/xterm modifier field (1 + bitmask: shift=1, alt=2,
// ctrl=4) into its components.
func splitMods(mods int) (shift, alt, ctrl bool, ok bool) {
	if mods < 1 {
		mods = 1
	}
	bits := mods - 1
	return bits&1 != 0, bits&2 != 0, bits&4 != 0, bits&^7 == 0
}

// keyFromTilde maps an xterm "CSI number ; modifiers ~" key to a KeyMsg for
// the common navigation keys.
func keyFromTilde(keynum, mods int) (tea.KeyMsg, bool) {
	shift, alt, ctrl, ok := splitMods(mods)
	if !ok {
		return tea.KeyMsg{}, false
	}
	switch keynum {
	case 1, 7:
		return navKeyMsg(tea.KeyHome, tea.KeyCtrlHome, tea.KeyShiftHome, shift, alt, ctrl), true
	case 4, 8:
		return navKeyMsg(tea.KeyEnd, tea.KeyCtrlEnd, tea.KeyShiftEnd, shift, alt, ctrl), true
	case 3:
		if ctrl || alt {
			return tea.KeyMsg{Type: tea.KeyDelete, Alt: true}, true
		}
		return tea.KeyMsg{Type: tea.KeyDelete}, true
	case 5:
		return navKeyMsg(tea.KeyPgUp, tea.KeyCtrlPgUp, tea.KeyPgUp, shift, alt, ctrl), true
	case 6:
		return navKeyMsg(tea.KeyPgDown, tea.KeyCtrlPgDown, tea.KeyPgDown, shift, alt, ctrl), true
	case 2:
		return tea.KeyMsg{Type: tea.KeyInsert}, true
	}
	return tea.KeyMsg{}, false
}

// navKeyMsg builds a navigation key message choosing the ctrl/shift variant
// where bubbletea defines one.
func navKeyMsg(plain, ctrlType, shiftType tea.KeyType, shift, alt, ctrl bool) tea.KeyMsg {
	if ctrl {
		return tea.KeyMsg{Type: ctrlType, Alt: alt}
	}
	if shift && !alt {
		return tea.KeyMsg{Type: shiftType}
	}
	return tea.KeyMsg{Type: plain, Alt: alt}
}

// decodeCSIUText decodes the "text as code points" field of a CSI-u report:
// colon-separated decimal Unicode code points.
func decodeCSIUText(field string) string {
	var b strings.Builder
	for _, p := range strings.Split(field, ":") {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			b.WriteRune(rune(n))
		}
	}
	return b.String()
}

// keyFromCSI translates a kitty/xterm key code + modifier field (1 + bitmask:
// shift=1, alt=2, ctrl=4) plus optional associated text into the equivalent
// bubbletea key message.
func keyFromCSI(code, mods int, text string) (tea.KeyMsg, bool) {
	shift, alt, ctrl, ok := splitMods(mods)
	// Only plain/shift/alt/ctrl are mapped; ignore super/hyper/meta/lock.
	if !ok {
		return tea.KeyMsg{}, false
	}
	// Kitty keyboard protocol encodes functional keys with private-use codes;
	// accept them so modified arrows/Home/End work whether the terminal sends
	// CSI-u or the legacy xterm encoding.
	switch code {
	case 57417:
		return navKeyMsg(tea.KeyLeft, tea.KeyCtrlLeft, tea.KeyShiftLeft, shift, alt, ctrl), true
	case 57418:
		return navKeyMsg(tea.KeyRight, tea.KeyCtrlRight, tea.KeyShiftRight, shift, alt, ctrl), true
	case 57419:
		return navKeyMsg(tea.KeyUp, tea.KeyCtrlUp, tea.KeyShiftUp, shift, alt, ctrl), true
	case 57420:
		return navKeyMsg(tea.KeyDown, tea.KeyCtrlDown, tea.KeyShiftDown, shift, alt, ctrl), true
	case 57421:
		return navKeyMsg(tea.KeyPgUp, tea.KeyCtrlPgUp, tea.KeyPgUp, shift, alt, ctrl), true
	case 57422:
		return navKeyMsg(tea.KeyPgDown, tea.KeyCtrlPgDown, tea.KeyPgDown, shift, alt, ctrl), true
	case 57423:
		return navKeyMsg(tea.KeyHome, tea.KeyCtrlHome, tea.KeyShiftHome, shift, alt, ctrl), true
	case 57424:
		return navKeyMsg(tea.KeyEnd, tea.KeyCtrlEnd, tea.KeyShiftEnd, shift, alt, ctrl), true
	case 57425:
		return tea.KeyMsg{Type: tea.KeyInsert}, true
	case 57426:
		if ctrl || alt {
			return tea.KeyMsg{Type: tea.KeyDelete, Alt: true}, true
		}
		return tea.KeyMsg{Type: tea.KeyDelete}, true
	}
	switch code {
	case 27: // Escape
		return tea.KeyMsg{Type: tea.KeyEsc, Alt: alt}, true
	case 13: // Enter
		if shift {
			return shiftEnterKeyMsg(), true
		}
		return tea.KeyMsg{Type: tea.KeyEnter, Alt: alt}, true
	case 9: // Tab
		if shift {
			return tea.KeyMsg{Type: tea.KeyShiftTab, Alt: alt}, true
		}
		return tea.KeyMsg{Type: tea.KeyTab, Alt: alt}, true
	case 127, 8: // Backspace
		// Alt/Ctrl+Backspace both mean "delete previous word" in the editor.
		return tea.KeyMsg{Type: tea.KeyBackspace, Alt: alt || ctrl}, true
	case 0:
		// Pure text event (IME input): use the associated text as typed.
		if text != "" && !ctrl && !alt {
			return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)}, true
		}
		return tea.KeyMsg{}, false
	}
	if ctrl {
		// Ctrl+Shift+Z is redo: bubbletea has no KeyCtrlShiftZ, so encode it
		// as KeyCtrlZ with Alt set (the same synthetic-Alt trick used for
		// Shift+Enter). Only plain Ctrl+Shift+Z gets that marker; real
		// Alt combinations keep their own meaning (Ctrl+Alt+Z still undoes,
		// never redoes).
		if code == 'z' || code == 'Z' {
			if shift && !alt {
				return tea.KeyMsg{Type: tea.KeyCtrlZ, Alt: true}, true
			}
			return tea.KeyMsg{Type: tea.KeyCtrlZ}, true
		}
		if code >= 'a' && code <= 'z' {
			return tea.KeyMsg{Type: tea.KeyType(code - 'a' + 1), Alt: alt}, true
		}
		if code >= 'A' && code <= 'Z' {
			return tea.KeyMsg{Type: tea.KeyType(code - 'A' + 1), Alt: alt}, true
		}
		switch code {
		case ' ':
			return tea.KeyMsg{Type: tea.KeyCtrlAt, Alt: alt}, true
		case '[':
			return tea.KeyMsg{Type: tea.KeyCtrlOpenBracket, Alt: alt}, true
		case '\\':
			return tea.KeyMsg{Type: tea.KeyCtrlBackslash, Alt: alt}, true
		case ']':
			return tea.KeyMsg{Type: tea.KeyCtrlCloseBracket, Alt: alt}, true
		case '^':
			return tea.KeyMsg{Type: tea.KeyCtrlCaret, Alt: alt}, true
		case '_':
			return tea.KeyMsg{Type: tea.KeyCtrlUnderscore, Alt: alt}, true
		}
		if code == '@' {
			return tea.KeyMsg{Type: tea.KeyCtrlAt, Alt: alt}, true
		}
		return tea.KeyMsg{}, false
	}
	// Prefer the associated text (handles shifted symbols and layouts) when
	// the terminal supplied it.
	if text != "" && !alt {
		if text == " " {
			return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}, true
		}
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)}, true
	}
	if code < 32 || code > 0x10FFFF {
		return tea.KeyMsg{}, false
	}
	r := rune(code)
	if shift && r >= 'a' && r <= 'z' {
		r = r - 'a' + 'A'
	}
	if alt {
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}, Alt: true}, true
	}
	if r == ' ' {
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}, true
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}, true
}

// rawUnknownCSI extracts the raw bytes of bubbletea's unexported
// unknownCSISequenceMsg. Its underlying type is a []byte; a type switch
// cannot name it, but reflection can read the slice. Ordinary KeyMsg, MouseMsg
// and other messages are not byte slices and return false.
func rawUnknownCSI(msg tea.Msg) ([]byte, bool) {
	if msg == nil {
		return nil, false
	}
	rv := reflect.ValueOf(msg)
	if rv.Kind() != reflect.Slice || rv.Type().Elem().Kind() != reflect.Uint8 {
		return nil, false
	}
	b := rv.Bytes()
	if len(b) == 0 {
		return nil, false
	}
	return b, true
}

// Escape sequences sent around the program run so terminals that support
// enhanced keyboard reporting report Shift+Enter distinctly from Enter.
// Terminals that do not recognise them ignore them.
//
//   - kitty keyboard protocol: push flag 1 ("disambiguate escape codes"). This
//     reports Esc, Ctrl/Alt+key and Shift+Enter as CSI-u while plain text
//     stays text; Enter/Tab/Backspace without modifiers keep their legacy
//     bytes. Disambiguating is what makes Shift+Enter arrive as CSI 13;2u
//     instead of the legacy \r.
//   - xterm modifyOtherKeys=2: reports modified keys (including Shift+Enter) as
//     CSI 27;mod;code~.
//
// Both are popped/reset on exit so the terminal is left as it was found.
const (
	KeyboardEnable  = "\x1b[>1u" + "\x1b[>4;2m"
	KeyboardDisable = "\x1b[<u" + "\x1b[>4m"
)
