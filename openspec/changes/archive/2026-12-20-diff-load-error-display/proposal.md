# Proposal

## Why

diff 页异步加载失败时（`diffLoadedMsg` 带 `err`，例如仓库不可读或外部条件导致 `git diff` 失败），`update` 把错误写进 `m.diffLines = []string{"diff failed: ..."}` 后立刻清空 `diffMeta`/`diffDisplay`/`diffCodePos`/`diffHunks`。`viewDiff` 只从 `diffDisplay` 取行绘制，于是整个正文空白（或只剩 `diff failed…` 没有对应 display 行），状态栏只显示页面 `Status` 的默认空闲提示，用户看不到失败原因，也不知道可以按 `r` 重试。

## What Changes

- `diffState` 增加 `diffErr string` 记录最近一次 diff 加载错误；成功加载或关闭 diff 时清空。
- `viewDiff` 在 `diffErr != ""` 时显示居中错误块：`diff failed: <err>`（错误色）、文件详情与模式、提示 `r retry · Esc back`；不再依赖 `diffDisplay`。
- diff 页 `Status` 在 `diffLoading` 时仍显示 `rendering…`，否则若有 `diffErr` 显示错误色 `diff failed: <err>`（与正文一致，状态栏优先展示页面级错误）。
- `diffReload`（`r`）先清空 `diffErr` 进入重新加载。
- 同步规格与测试。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: diff 加载失败时在正文与状态栏显示错误原因并提供 `r` 重试提示，而不是空白。

## Impact

- `internal/ui/model.go`（`diffState.diffErr`、`diffLoadedMsg` 错误分支）、`internal/ui/diff.go`（`viewDiff` 错误分支、`diffReload`/`applyDiffLoaded`/`closeDiff` 清空）、`internal/ui/pagespec.go`（diff `Status`）、测试与规格。
