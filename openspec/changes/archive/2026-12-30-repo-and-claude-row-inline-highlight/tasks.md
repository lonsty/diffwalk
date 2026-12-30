# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/render.go`：共享 `highlightBg` helper；`tree.go` `renderRow` 改用。
- [x] 1.2 `internal/ui/repo_picker.go` `renderRepoRow`、`internal/ui/claude_sessions.go` `renderClaudeRow` 使用内联高亮；目录计数去掉 `fg()` 中间字符串。

## 2. 测试与校验

- [x] 2.1 `internal/ui/picker_inline_highlight_test.go` 参考对比 + 选中行分配基准。
- [x] 2.2 CI 等价检查 + `openspec validate repo-and-claude-row-inline-highlight --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
