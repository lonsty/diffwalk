# Tasks

## 1. 实现 Claude 会话过滤

- [x] 1.1 `internal/claude/sessions.go`：`MatchQuery`。
- [x] 1.2 `internal/ui/claude_sessions.go`：`filterMode`/`filter`、`claudeVisibleSessions`、`claudeStartFilter`、`claudeCancel`、`applyClaudeFilterKey`、视图/标题/尾行/鼠标/发送走可见列表、打开/关闭/rescan 过滤生命周期。
- [x] 1.3 `internal/ui/textinput.go`：`inputClaudeFilter`；`internal/ui/keymap.go`：`claude-filter` 与 `claude-cancel` 绑定/文案；`internal/ui/pagespec.go`：Claude 页 Title/Tail/Badge/Hint。

## 2. 测试与文档

- [x] 2.1 `internal/claude`、`internal/ui` 新增过滤测试；更新 README 键位（`UPDATE_README=1`）与 Claude 会话选择器说明。
- [x] 2.2 CI 等价检查：gofmt、vet、vet -tags preview、`env -u NO_COLOR go test -race ./...`、build。
- [x] 2.3 `openspec validate claude-picker-filter-and-sort --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
