# Proposal

## Why

当前各页面的返回/退出键语义分裂：`Esc` 与 `q` 在 tree、diff、ref picker、claude、repo picker、help 上行为不一致（例如 diff 页 `Esc` 从仓库列表进入时直接跳过 tree 回到仓库列表，而 `q` 只回 tree；tree 有过滤串时 `q` 直接退出而非清过滤），`h`/`←` 在 diff/claude 是返回键、在 tree/repo 是折叠/父级。用户需要一套可预测、逐级返回的统一导航规则。

## What Changes

- 统一 `Esc` 与 `q` 在非文本输入页面的语义为「返回一级」（逐级返回阶梯）：先退出当前输入/模式或清除过滤/搜索，再关闭覆盖层，再 diff → tree，再 tree → 仓库列表（仅当从仓库列表进入），最后顶层退出。
- `h`/`←` 不再承担返回语义，只做结构导航（tree/repo 折叠或回父级，picker 切列）。
- 移除 diff 页 `h`/`←` 作为关闭 diff 的别名；diff 页返回只走 `Esc`/`q`（逐级）。
- fromPicker 场景下，diff 页先回 tree，再回仓库列表（不再一步跳过 tree）。
- 帮助覆盖层、确认态、outdated 模式、outdated 预挂载等既有模态对返回键的现有局部语义保持不变，并统一纳入返回阶梯。
- 不保留旧键位的兼容别名；同步更新 `keymap` 表、帮助、`--help`、README 与 `terminal-ui` 规格。

## Capabilities

### New Capabilities

### Modified Capabilities

- `terminal-ui`: 记录统一的返回导航规则（`Esc`/`q` 逐级返回、`h`/`←` 仅结构导航）、fromPicker 返回路径、帮助/测试与键位文案同步。

## Impact

- 代码：`internal/ui/pagespec.go`、`internal/ui/model.go`、`internal/ui/diff.go`、`internal/ui/picker.go`、`internal/ui/help.go`、`internal/ui/claude_sessions.go`、`internal/ui/keymap.go`。
- 测试：`internal/ui/keymap_test.go`、`internal/ui/repo_picker_test.go`、`internal/ui/review_fix_test.go`、`internal/ui/tree_filter_test.go`、`internal/ui/model_test.go` 等返回行为相关用例。
- 文档：`README.md`（键位块由 `UPDATE_README=1` 重新生成）。
