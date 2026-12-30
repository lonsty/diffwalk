# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/comment_editor.go`：快照栈、`pushUndo`/`endTyping`/`undo`/`redo`、各修改入口分组与边界、`handleKey` 的 `KeyCtrlZ`（Alt 重做）。
- [x] 1.2 `internal/ui/keys.go`：JSON/CSI-u `ctrl+shift+z` 合成重做键解码。
- [x] 1.3 `internal/ui/keymap.go`：`editor-undo`/`editor-redo` 条目；README 编辑器段与 `UPDATE_README=1` 生成 keys 块。

## 2. 测试与校验

- [x] 2.1 `internal/ui/editor_test.go` 撤销/重做覆盖（键入合并、边界、各类删除、yank、redo 清空、上限、光标、dirty/orig、空栈）。
- [x] 2.2 `internal/ui/keys_test.go` ctrl+shift+z 解码；文档一致性测试。
- [x] 2.3 CI 等价检查 + `openspec validate comment-editor-undo-redo --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
