package ui

import (
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// editor_external.go implements the comment editor's Ctrl+O escape hatch:
// write the current buffer to a temporary file, run $VISUAL/$EDITOR on it
// with the terminal released, and load the edited text back as one undoable
// edit.

// externalEditor is a parsed $VISUAL/$EDITOR command: the program plus its
// arguments (for example "code --wait").
type externalEditor struct {
	name string
	args []string
}

// command builds the external editor invocation for path.
func (e externalEditor) command(path string) *exec.Cmd {
	args := append(append([]string(nil), e.args...), path)
	return exec.Command(e.name, args...)
}

// splitEditorCommand splits a $VISUAL/$EDITOR value into argv fields: runs
// of whitespace separate fields, single/double quotes group a field (so
// vim -c 'set ft=markdown' keeps its command together), and a backslash
// escapes the next character outside single quotes. An unterminated quote
// takes the rest of the value.
func splitEditorCommand(v string) []string {
	var out []string
	var cur strings.Builder
	inField := false
	var quote rune
	escaped := false
	for _, r := range v {
		switch {
		case escaped:
			cur.WriteRune(r)
			inField = true
			escaped = false
		case r == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote = r
			inField = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if inField {
				out = append(out, cur.String())
				cur.Reset()
				inField = false
			}
		default:
			cur.WriteRune(r)
			inField = true
		}
	}
	if escaped {
		cur.WriteByte('\\')
		inField = true
	}
	if inField {
		out = append(out, cur.String())
	}
	return out
}

// externalEditorCommandFromEnv resolves the editor command: $VISUAL wins
// over $EDITOR, values are split with shell-style quoting (see
// splitEditorCommand), and an empty or whitespace-only value is ignored. The
// first field is the program; the rest are its arguments.
func externalEditorCommandFromEnv(getenv func(string) string) (externalEditor, bool) {
	for _, key := range []string{"VISUAL", "EDITOR"} {
		fields := splitEditorCommand(getenv(key))
		if len(fields) == 0 {
			continue
		}
		return externalEditor{name: fields[0], args: fields[1:]}, true
	}
	return externalEditor{}, false
}

// runExternalEditor runs the editor command on path with the terminal
// released (tea.ExecProcess) and reports the outcome through cb. It is a
// variable so tests can substitute a synchronous fake.
//
// After the process exits, bubbletea restores termios and bracketed paste but
// not the kitty keyboard protocol / modifyOtherKeys that main.go enabled at
// startup; the editor command may have reset them (vim does), so the enable
// sequence is re-emitted before handing the done message back.
var runExternalEditor = func(ed externalEditor, path string, cb tea.ExecCallback) tea.Cmd {
	return tea.ExecProcess(ed.command(path), func(err error) tea.Msg {
		if msg := cb(err); msg != nil {
			return editorDoneMsgWithKeyboard(msg)
		}
		return nil
	})
}

// editorDoneMsgWithKeyboard re-emits the enhanced keyboard enable sequence
// before returning the editor done message so Shift+Enter and Ctrl+Shift+Z
// keep working after an external editor reset the terminal modes.
func editorDoneMsgWithKeyboard(msg tea.Msg) tea.Msg {
	print(KeyboardEnable)
	return msg
}

// editorDoneMsg reports that an external editor process for path exited.
type editorDoneMsg struct {
	path string
	err  error
}

// openExternalEditor writes the current editor buffer to a temp file and
// starts $VISUAL/$EDITOR on it. A missing editor or temp-file failure sets a
// notice and leaves the buffer untouched.
func (m *model) openExternalEditor() tea.Cmd {
	if !m.editor.open || m.editor.externalFile != "" {
		return nil
	}
	ed, ok := externalEditorCommandFromEnv(os.Getenv)
	if !ok {
		m.setNotice("set VISUAL or EDITOR to open an external editor")
		return nil
	}
	f, err := os.CreateTemp("", "diffwalk-comment-*.md")
	if err != nil {
		m.setNotice("editor failed: " + err.Error())
		return nil
	}
	path := f.Name()
	_, werr := f.WriteString(m.editor.text())
	cerr := f.Close()
	if werr != nil || cerr != nil {
		_ = os.Remove(path)
		if werr == nil {
			werr = cerr
		}
		m.setNotice("editor failed: " + werr.Error())
		return nil
	}
	m.editor.externalFile = path
	return runExternalEditor(ed, path, func(err error) tea.Msg {
		return editorDoneMsg{path: path, err: err}
	})
}

// applyEditorDone installs the result of an external editor run: it deletes
// the temp file, reports failures, and loads the edited text back when the
// editor is still open on that same temp file. A result arriving after the
// editor closed is discarded (besides cleaning up the file).
func (m *model) applyEditorDone(msg editorDoneMsg) {
	defer os.Remove(msg.path)
	if !m.editor.open || m.editor.externalFile != msg.path {
		return
	}
	m.editor.externalFile = ""
	if msg.err != nil {
		m.setNotice("editor failed: " + msg.err.Error())
		return
	}
	raw, err := os.ReadFile(msg.path)
	if err != nil {
		m.setNotice("editor failed: " + err.Error())
		return
	}
	if m.editor.applyExternalText(string(raw)) {
		m.setNotice("updated from editor")
	} else {
		m.setNotice("no changes from editor")
	}
	m.rebuildEditorDisplay()
}

// applyExternalText replaces the editor buffer with externally edited text
// as one undoable edit. It reports whether the text actually changed; an
// unchanged (or whitespace-only equivalent) result leaves the undo stack and
// cursor alone.
func (e *commentEditor) applyExternalText(raw string) bool {
	next := cleanEditorInput(raw)
	if next == e.text() {
		return false
	}
	e.endTyping()
	e.pushUndo(false)
	e.lines = strings.Split(next, "\n")
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	e.curLine = len(e.lines) - 1
	e.curCol = len([]rune(e.lines[e.curLine]))
	e.off = 0
	e.goalCol = -1
	e.kill = ""
	return true
}
