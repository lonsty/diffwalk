# Design

## 流程

- `commentEditor` 增加 `externalFile string`（正在外部编辑的临时文件路径，空表示无）。
- `model.openExternalEditor() tea.Cmd`：
  1. 若 `m.editor.externalFile != ""` 返回 nil（已在运行）。
  2. `ed := m.externalEditorCommand()` 解析 `$VISUAL`/`$EDITOR`（`strings.TrimSpace`，shell 风格引号/反斜杠切分（`splitEditorCommand`），首个 token 非空）。为空时 `setNotice("set VISUAL or EDITOR to open an external editor")` 返回 nil。
  3. `os.CreateTemp("", "diffwalk-comment-*.md")`，写入 `m.editor.text()`，关闭文件并 `Chmod(0600)`；失败提示 `editor failed: <err>`。
  4. 记录 `m.editor.externalFile = path`；返回命令执行 `runExternalEditor(ed, path, func(err error) tea.Msg { return editorDoneMsg{path: path, err: err} })`。
- `internal/ui/editor_external.go`：
  - `type externalEditor struct{ name string; args []string }`，`command(path string) *exec.Cmd`。
  - `var runExternalEditor = func(ed externalEditor, path string, cb func(error) tea.Msg) tea.Cmd { return tea.ExecProcess(ed.command(path), cb) }`（测试可替换）。
  - `externalEditorCommandFromEnv(getenv func(string) string) (externalEditor, bool)`：先 `$VISUAL` 后 `$EDITOR`。
  - `editorDoneMsg{path string; err error}`：`Update` 中处理——仅当 `m.editor.open && m.editor.externalFile == msg.path`（防止编辑器已关闭后迟到结果）才应用；删除临时文件；`err != nil` 提示 `editor failed: ...`；读回文件失败同样提示；成功则 `applyExternalText(text)`。
- `commentEditor.applyExternalText(raw string) bool`：`cleanEditorInput(raw)` 后若 `strings.TrimSpace(new) == strings.TrimSpace(e.text())` 返回 false（不记撤销步）；否则 `e.endTyping(); e.pushUndo(false)` 把当前状态压栈（redo 清空，与普通编辑一致），`e.lines = split(new)`，光标置末尾，`goalCol=-1`，返回 true（dirty 自然由 orig 比较得出，可 Esc 确认丢弃）。
- `updateCommentEditor`：在 Ctrl+C 检查后、confirm 分支前处理 `msg.Type == tea.KeyCtrlO`：confirm 态直接消费忽略；否则 `m.setNotice("")` 并返回 `m, m.openExternalEditor()`。
- 保存/取消时 `m.editor = commentEditor{}`，若遗留 `externalFile` 且无在途进程（不可达，confirm 忽略 Ctrl+O），无需额外清理；迟到 msg 因 `m.editor.open == false` 被丢弃并删除文件。

## 键位与文档

- `keymap.go` 新增 `{ID: "editor-external", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+o", ReadmeKeys: "`Ctrl+O`", Long: "open the comment in $VISUAL/$EDITOR and load the edited text back (undoable)"}`。
- README 编辑器段落与键位块、帮助页经 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 重生成。

## 测试

`internal/ui/editor_external_test.go`（替换 `runExternalEditor` 为同步写入测试文件并调用 callback 的假实现）：
1. `$EDITOR` 未设置时 `Ctrl+O` 提示 `set VISUAL or EDITOR...` 且不创建外部文件、编辑器内容不变。
2. `$VISUAL` 优先于 `$EDITOR`；带参数（`code --wait`）命令构造正确（`externalEditorCommandFromEnv` 单测）。
3. 外部编辑器改写文本后回填：缓冲变为新文本，`Ctrl+Z` 一次撤销恢复原文本，`Enter` 保存评论为外部编辑后的内容；临时文件已被删除。
4. 外部编辑器未改动文件：提示 `no changes from editor`，不产生撤销步（`undoStack` 长度不变）。
5. 外部编辑器返回错误：提示 `editor failed: ...` 且原文本保留；回复模式下外部编辑同样生效且历史保持。
6. 帮助/README 含 `ctrl+o` 条目。
