# Proposal

## Why

界面与导出/发送提示把数量为 1 的计数仍显示为复数：`exported 1 comments`、`sent 1 comments`，标题 `1 files · 1 reviewed`、`1 repos`、`1 sessions`。评论计数已经有正确的单复数（`1 comment`），其余计数也应统一为普通英语单复数，避免界面显得粗糙。

## What Changes

- 导出/发送提示按数量选择 `comment`/`comments`。
- 文件树标题 `N files`、仓库选择页标题 `N repos`（及过滤 `m/N repos`）、Claude 会话页标题 `N sessions` 在数量为 1 时使用单数；`reviewed` 统计数不变。
- 帮助/README 中的命令说明不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: Header 信息层次与 ref chips / 统一底部状态栏反馈补充计数单复数规则。

## Impact

- `internal/ui/pagespec.go`、`internal/ui/comment_export.go`、`internal/ui/claude_sessions.go`。
- 更新测试里对 `1 comments` 的断言，并补充标题单复数测试。
