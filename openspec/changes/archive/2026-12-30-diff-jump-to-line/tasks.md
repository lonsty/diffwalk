# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/textinput.go`：`inputDiffJump` 与 `applyDiffJumpKey`；`blurTextInput`。
- [x] 1.2 `internal/ui/model.go` / `diff.go`：`jumpOpen`/`jumpInput`、`diffStartJump`、`jumpToLine`、清理路径。
- [x] 1.3 `internal/ui/pagespec.go` / `keymap.go`：badge、hint、`diff-goto-line` 与 jump hint 条目；README 说明与 Limitations。

## 2. 测试与校验

- [x] 2.1 新增 `internal/ui/diff_jump_test.go`；更新 keymap dispatch 测试。
- [x] 2.2 CI 等价检查 + `openspec validate diff-jump-to-line --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
