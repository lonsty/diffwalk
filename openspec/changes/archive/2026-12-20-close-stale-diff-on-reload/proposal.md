# Proposal

## Why

异步重新加载变更列表（树页 `r`、`R` fetch 完成、切换 ref 后立即打开文件）落地时，如果 diff 页正在显示的文件已经离开变更集（例如 agent 把改动还原了），当前实现仍对该路径调用 `loadCmdModeOpt`：`git diff` 返回空输出，diff 页继续停留并显示 `no changes in this file` 与过期的文件标题，用户看到的是一个已经不在变更列表里的文件，而不是回到树页并得知文件已离开变更集。

## What Changes

- `reloadMsg` 处理中，若 diff 页正在显示且该路径不在新变更列表（`fileAt(m.diffPath) == nil`），不再刷新 diff，而是关闭 diff 回到树页（沿用 `closeDiff` 清理状态与树光标规则），并在状态栏提示 `<path> is no longer in the change set`。
- 文件仍在变更集中时保持现有行为（复用刚算出的 outdated，不再重复计算）。
- 不改变 diff 页 `r` 仅刷新当前文件的行为（文件被还原时 `no changes in this file` 仍是该动作的预期结果）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 重新加载后当前 diff 文件已不在变更集时自动关闭 diff 返回树页并给出可见提示。

## Impact

- `internal/ui/model.go`: `reloadMsg` 分支增加文件存在性检查。
- 测试：新增回归测试覆盖 reload 后 diff 文件离开变更集；同步规格。
