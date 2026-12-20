# Proposal

## Why

在 diff 页用 `J`/`K` 浏览多个文件后按 `Esc` 返回文件树，或从 diff 页跳转时，树上的光标仍停在最初打开的那个文件行，而不是当前正在看的文件。用户回到树后需要重新寻找位置，不符合成熟应用“返回时定位到当前项”的习惯。

## What Changes

- 在 diff 页进行相邻文件导航（`J`/`K`）时，同步更新树光标到当前 diff 文件所在行；若当前文件行被折叠/过滤掉则保持不变。
- 关闭 diff 返回树页时（`Esc`/`q`、`c` 切换比较模式返回、`s`/`t` 返回），把树光标定位到刚查看的 diff 文件行并让其可见。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 文件树页面 / 相邻文件导航补充树光标跟随当前 diff 文件。

## Impact

- `internal/ui/diff.go`、`internal/ui/tree.go`、`internal/ui/back.go`: 新增定位树行并同步焦点的辅助函数。
- 测试：`J`/`K` 后返回树光标位于当前文件；文件不可见时保持。
