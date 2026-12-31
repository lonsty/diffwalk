# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/editor_external.go`：`externalEditor` 解析、`runExternalEditor` 可替换执行器、`editorDoneMsg` 与结果应用。
- [x] 1.2 `internal/ui/comment_editor.go`：`externalFile` 字段、`openExternalEditor`、`applyExternalText`、`Ctrl+O` 入口（确认态忽略）。
- [x] 1.3 `internal/ui/model.go`：`Update` 处理 `editorDoneMsg`；`keymap.go` 新增 `editor-external` 并重生成 README 键位块；README 编辑器说明补充。

## 2. 测试与校验

- [x] 2.1 `internal/ui/editor_external_test.go` 覆盖未设置变量、$VISUAL 优先与参数、回填撤销、无改动、失败、回复模式、键位文档。
- [x] 2.2 CI 等价检查 + `openspec validate editor-external-open --strict` + `/code-review medium` 修正。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
