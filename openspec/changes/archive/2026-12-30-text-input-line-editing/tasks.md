# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/textinput.go`：`lineInput` 类型与方法、统一编辑键分派。
- [x] 1.2 树过滤/diff 搜索/repo 过滤/Claude 过滤/help 搜索/picker 过滤接入光标与刷新。
- [x] 1.3 `internal/ui/keymap.go`：`input-edit` 说明条目；README 重新生成。

## 2. 测试与校验

- [x] 2.1 新增 `internal/ui/text_input_edit_test.go`。
- [x] 2.2 回归既有输入测试；CI 等价检查 + `openspec validate text-input-line-editing --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
