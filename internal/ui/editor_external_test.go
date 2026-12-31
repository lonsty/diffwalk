package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// fakeExternalEditor replaces runExternalEditor with a synchronous fake: it
// records the parsed command and temp path, optionally rewrites the file, and
// returns a command carrying the done message.
func fakeExternalEditor(t *testing.T, rewrite func(path string) error, runErr error) (calls *[]externalEditor, paths *[]string) {
	t.Helper()
	orig := runExternalEditor
	var edCalls []externalEditor
	var filePaths []string
	runExternalEditor = func(ed externalEditor, path string, cb tea.ExecCallback) tea.Cmd {
		edCalls = append(edCalls, ed)
		filePaths = append(filePaths, path)
		return func() tea.Msg {
			if rewrite != nil {
				if err := rewrite(path); err != nil {
					return cb(err)
				}
			}
			return cb(runErr)
		}
	}
	t.Cleanup(func() { runExternalEditor = orig })
	return &edCalls, &filePaths
}

func openEditorModel(t *testing.T, text string) model {
	t.Helper()
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open {
		t.Fatal("i should open the comment editor")
	}
	if text != "" {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
		m = nm.(model)
	}
	return m
}

func ctrlO(m model) (model, tea.Cmd) {
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	return nm.(model), cmd
}

func TestExternalEditorEnvSelection(t *testing.T) {
	env := func(kv map[string]string) func(string) string {
		return func(k string) string { return kv[k] }
	}
	if _, ok := externalEditorCommandFromEnv(env(nil)); ok {
		t.Fatal("empty env should report no editor")
	}
	if _, ok := externalEditorCommandFromEnv(env(map[string]string{"EDITOR": "  "})); ok {
		t.Fatal("blank EDITOR should report no editor")
	}
	ed, ok := externalEditorCommandFromEnv(env(map[string]string{"EDITOR": "nano"}))
	if !ok || ed.name != "nano" || len(ed.args) != 0 {
		t.Fatalf("EDITOR parse = %+v ok=%v", ed, ok)
	}
	ed, ok = externalEditorCommandFromEnv(env(map[string]string{"VISUAL": "code --wait --reuse-window", "EDITOR": "nano"}))
	if !ok || ed.name != "code" || strings.Join(ed.args, " ") != "--wait --reuse-window" {
		t.Fatalf("VISUAL parse = %+v ok=%v, want code --wait --reuse-window", ed, ok)
	}
	cmd := ed.command("/tmp/x.md")
	if len(cmd.Args) != 4 || cmd.Args[0] != "code" || cmd.Args[3] != "/tmp/x.md" {
		t.Fatalf("command args = %v", cmd.Args)
	}
}

func TestExternalEditorUnsetEnvNoticesAndKeepsBuffer(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	m := openEditorModel(t, "draft")
	nm, cmd := ctrlO(m)
	m = nm
	if cmd != nil {
		t.Fatal("no editor env must not start a command")
	}
	if !strings.Contains(m.notice, "set VISUAL or EDITOR to open an external editor") {
		t.Fatalf("notice = %q", m.notice)
	}
	if m.editor.text() != "draft" || !m.editor.open {
		t.Fatalf("buffer changed: %q open=%v", m.editor.text(), m.editor.open)
	}
}

func TestExternalEditorLoadsTextUndoableAndDeletesTemp(t *testing.T) {
	t.Setenv("VISUAL", "code --wait")
	t.Setenv("EDITOR", "nano")
	edCalls, paths := fakeExternalEditor(t, func(path string) error {
		return os.WriteFile(path, []byte("external\nbody\r\n"), 0o600)
	}, nil)
	m := openEditorModel(t, "draft")
	nm, cmd := ctrlO(m)
	m = nm
	if cmd == nil {
		t.Fatal("Ctrl+O should start the external editor")
	}
	if len(*edCalls) != 1 || (*edCalls)[0].name != "code" || strings.Join((*edCalls)[0].args, " ") != "--wait" {
		t.Fatalf("editor invoked = %+v", *edCalls)
	}
	if len(*paths) != 1 || !strings.HasSuffix((*paths)[0], ".md") {
		t.Fatalf("temp paths = %v", *paths)
	}
	tmp := (*paths)[0]
	if fi, err := os.Stat(tmp); err != nil || fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("temp file mode = %v err=%v, want owner-only", fi, err)
	}
	m = runCmd(m, cmd)
	if m.editor.text() != "external\nbody\n" {
		t.Fatalf("loaded text = %q, want external body normalized", m.editor.text())
	}
	if m.notice != "updated from editor" {
		t.Fatalf("notice = %q", m.notice)
	}
	if _, err := os.Stat(tmp); !os.IsNotExist(err) {
		t.Fatalf("temp file should be deleted, stat err=%v", err)
	}
	if !m.editor.dirty() {
		t.Fatal("external change should make the editor dirty")
	}
	// One Ctrl+Z restores the original draft (single undo step).
	nm2, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	m = nm2.(model)
	if m.editor.text() != "draft" {
		t.Fatalf("after undo text = %q, want draft", m.editor.text())
	}
	// Redo returns the external text, and Enter saves it.
	nm2, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlZ, Alt: true})
	m = nm2.(model)
	if m.editor.text() != "external\nbody\n" {
		t.Fatalf("after redo text = %q", m.editor.text())
	}
	nm2, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm2.(model)
	c, ok := m.commentFor(1, 1)
	if !ok || !strings.Contains(c.RootText(), "external") {
		t.Fatalf("saved comment = %+v ok=%v", c, ok)
	}
}

func TestExternalEditorNoChangesAndFailure(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	_, paths := fakeExternalEditor(t, nil, nil) // editor exits without touching file
	m := openEditorModel(t, "draft")
	beforeUndo := len(m.editor.undoStack)
	nm, cmd := ctrlO(m)
	m = runCmd(nm, cmd)
	if m.notice != "no changes from editor" {
		t.Fatalf("notice = %q, want no changes from editor", m.notice)
	}
	if len(m.editor.undoStack) != beforeUndo || m.editor.text() != "draft" {
		t.Fatalf("no-change run altered buffer/undo: %q stack=%d", m.editor.text(), len(m.editor.undoStack))
	}
	if _, err := os.Stat((*paths)[0]); !os.IsNotExist(err) {
		t.Fatalf("temp file not deleted after no-change run: %v", err)
	}

	// A failing editor process keeps the original text and notices the error.
	fakeExternalEditor(t, nil, errors.New("exit status 1"))
	m = openEditorModel(t, "draft")
	nm, cmd = ctrlO(m)
	m = runCmd(nm, cmd)
	if !strings.Contains(m.notice, "editor failed: exit status 1") {
		t.Fatalf("failure notice = %q", m.notice)
	}
	if m.editor.text() != "draft" || !m.editor.open {
		t.Fatalf("failure altered buffer/open: %q open=%v", m.editor.text(), m.editor.open)
	}
	if m.editor.externalFile != "" {
		t.Fatalf("externalFile not cleared after failure: %q", m.editor.externalFile)
	}
}

func TestExternalEditorReplyModeAndConfirmStates(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	fakeExternalEditor(t, func(path string) error {
		return os.WriteFile(path, []byte("edited reply"), 0o600)
	}, nil)
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.setComment(0, 2, "TWO", "root body")
	m.rebuildDiffDisplay()
	m.diffCur = 3 // the new-side line 2 carrying the comment
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	if !m.editor.open || m.editor.mode != editorReply {
		t.Fatalf("a should open the reply editor: open=%v mode=%v", m.editor.open, m.editor.mode)
	}
	em, cmd := ctrlO(m)
	m = runCmd(em, cmd)
	if m.editor.text() != "edited reply" || m.editor.mode != editorReply || len(m.editor.history) == 0 {
		t.Fatalf("reply editor state after external: text=%q mode=%v history=%d", m.editor.text(), m.editor.mode, len(m.editor.history))
	}
	if !strings.Contains(m.notice, "updated from editor") {
		t.Fatalf("reply notice = %q", m.notice)
	}
	// Confirm prompt (discard) consumes Ctrl+O without launching an editor.
	m.editor.confirmDiscard = true
	em, cmd = ctrlO(m)
	m = em
	// In a confirmation state Ctrl+O is consumed and ignored: the prompt
	// stays armed and no external editor launches.
	if cmd != nil || !m.editor.confirmDiscard || m.editor.externalFile != "" {
		t.Fatalf("Ctrl+O in confirmDiscard should keep the prompt: cmd=%v confirm=%v ext=%q", cmd != nil, m.editor.confirmDiscard, m.editor.externalFile)
	}
}

func TestExternalEditorResultAfterCloseIsDiscarded(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	_, paths := fakeExternalEditor(t, func(path string) error {
		return os.WriteFile(path, []byte("late"), 0o600)
	}, nil)
	m := openEditorModel(t, "draft")
	em, cmd := ctrlO(m)
	m = em
	tmp := m.editor.externalFile
	// Close the editor before the process result lands (e.g. Esc).
	m.editor = commentEditor{}
	m = runCmd(m, cmd)
	if m.editor.open {
		t.Fatal("late external result must not reopen the closed editor")
	}
	if _, err := os.Stat((*paths)[0]); !os.IsNotExist(err) {
		t.Fatalf("late result should still delete the temp file: %v", err)
	}
	if tmp == "" {
		t.Fatal("temp path not recorded")
	}
}

func TestExternalEditorDoubleCtrlONoSecondProcess(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	edCalls, _ := fakeExternalEditor(t, nil, nil)
	m := openEditorModel(t, "draft")
	em, cmd := ctrlO(m)
	m = em
	if cmd == nil {
		t.Fatal("first Ctrl+O should start an editor")
	}
	em, cmd2 := ctrlO(m)
	m = em
	if cmd2 != nil {
		t.Fatal("Ctrl+O while a run is pending must not start a second process")
	}
	if len(*edCalls) != 1 {
		t.Fatalf("editor calls = %d, want 1", len(*edCalls))
	}
	_ = filepath.Separator
}

func TestExternalEditorDocsAndKeymap(t *testing.T) {
	_, base := newModelRepo(t)
	help := stripANSI(strings.Join(base.helpLines(), "\n"))
	if !strings.Contains(help, "ctrl+o") || !strings.Contains(help, "$VISUAL/$EDITOR") {
		t.Fatalf("help missing external editor entry:\n%s", help)
	}
	if !strings.Contains(KeymapUsageText(), "ctrl+o") {
		t.Fatal("--help missing ctrl+o external editor entry")
	}
	if e := keymapByID["editor-external"]; e == nil || e.Keys != "ctrl+o" {
		t.Fatalf("editor-external keymap entry = %+v", e)
	}
}

func TestExternalEditorSplitCommandQuoting(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"vim", []string{"vim"}},
		{"  code   --wait  ", []string{"code", "--wait"}},
		{"vim -c 'set ft=markdown'", []string{"vim", "-c", "set ft=markdown"}},
		{`vim -c "set ft=markdown"`, []string{"vim", "-c", "set ft=markdown"}},
		{`"/path with spaces/ed" +1`, []string{"/path with spaces/ed", "+1"}},
		{`nano \"quoted\"`, []string{"nano", `"quoted"`}},
		{`sh -c 'unterminated`, []string{"sh", "-c", "unterminated"}},
		{"   ", []string{}},
	}
	for _, c := range cases {
		got := splitEditorCommand(c.in)
		if len(got) != len(c.want) {
			t.Fatalf("splitEditorCommand(%q) = %v, want %v", c.in, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("splitEditorCommand(%q) = %v, want %v", c.in, got, c.want)
			}
		}
	}
	ed, ok := externalEditorCommandFromEnv(func(k string) string {
		if k == "VISUAL" {
			return "vim -c 'set ft=markdown'"
		}
		return ""
	})
	if !ok || ed.name != "vim" || len(ed.args) != 2 || ed.args[1] != "set ft=markdown" {
		t.Fatalf("quoted VISUAL parse = %+v ok=%v", ed, ok)
	}
}

func TestExternalEditorModifiesWhitespaceOnlyText(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	fakeExternalEditor(t, func(path string) error {
		return os.WriteFile(path, []byte("draft\n\n"), 0o600)
	}, nil)
	m := openEditorModel(t, "draft")
	nm, cmd := ctrlO(m)
	m = runCmd(nm, cmd)
	if m.editor.text() != "draft\n\n" {
		t.Fatalf("whitespace edit not loaded: %q", m.editor.text())
	}
	if m.notice != "updated from editor" {
		t.Fatalf("notice = %q, want updated from editor", m.notice)
	}
}

func TestExternalEditorConfirmPromptKeepsStateOnCtrlO(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	edCalls, _ := fakeExternalEditor(t, nil, nil)
	m := openEditorModel(t, "draft")
	// Arm the discard confirmation, then try Ctrl+O: the prompt must stay
	// armed and no external process may start.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.editor.confirmDiscard {
		t.Fatal("Esc on a dirty editor should arm confirmDiscard")
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	m = nm.(model)
	if cmd != nil || !m.editor.confirmDiscard || m.editor.externalFile != "" || len(*edCalls) != 0 {
		t.Fatalf("Ctrl+O in confirmDiscard must keep the prompt: cmd=%v confirm=%v ext=%q calls=%d",
			cmd != nil, m.editor.confirmDiscard, m.editor.externalFile, len(*edCalls))
	}
	// Same for the quit confirmation.
	m.editor.confirmDiscard = false
	m.editor.confirmQuit = true
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	m = nm.(model)
	if cmd != nil || !m.editor.confirmQuit || len(*edCalls) != 0 {
		t.Fatalf("Ctrl+O in confirmQuit must keep the prompt: cmd=%v confirm=%v calls=%d", cmd != nil, m.editor.confirmQuit, len(*edCalls))
	}
}

func TestExternalEditorIgnoresKeysWhilePending(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	fakeExternalEditor(t, func(path string) error {
		return os.WriteFile(path, []byte("external"), 0o600)
	}, nil)
	m := openEditorModel(t, "draft")
	nm, cmd := ctrlO(m)
	m = nm
	if m.editor.externalFile == "" {
		t.Fatal("externalFile should be set while the editor runs")
	}
	// A key queued before the done message is dropped, not applied.
	nm2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Q")})
	m = nm2.(model)
	if m.editor.text() != "draft" {
		t.Fatalf("key during pending external run edited the buffer: %q", m.editor.text())
	}
	m = runCmd(m, cmd)
	if m.editor.text() != "external" {
		t.Fatalf("external text not loaded: %q", m.editor.text())
	}
}
