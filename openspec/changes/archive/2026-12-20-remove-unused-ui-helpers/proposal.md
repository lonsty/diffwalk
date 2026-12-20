# Proposal

## Why

代码覆盖率扫描发现若干从早期重构/拆分中遗留、当前零调用的内部函数与包装，它们增加阅读与维护负担，也会让读者误以为仍有调用路径（例如 `outdatedTargets` 与现行 `outdatedAllTargets` 语义冲突的注释、`clipPlain`/`ansiTruncatePlain` 已由 `ansi.Truncate` 取代）。

## What Changes

- 删除 `internal/ui` 中无调用方的函数：`outdatedTargets`、`reattachCurrent`、`preAttachAnchor`、`preAttachLineIndex`、`toggleCommentFold`、`commentResolved`、`commentSummary`、`clipPlain`、`ansiTruncatePlain`、`applyQuickPick`、`headerRight`、`repoViewportCap`、`pickState.offset`。
- 删除无调用方的导出包装：`git.Repository.HeadShort`、`store.DBPath`、`claude.DefaultConfigDir`。
- 不改变任何外部可观察行为；不修改测试覆盖的现有路径。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无：纯死代码清理。）

## Impact

- `internal/ui/comment_outdated.go`、`internal/ui/comment.go`、`internal/ui/comment_card.go`、`internal/ui/comment_editor.go`、`internal/ui/quickpick.go`、`internal/ui/repo_picker.go`、`internal/ui/picker.go`、`internal/git/git.go`、`internal/store/store.go`、`internal/claude/sessions.go`。
