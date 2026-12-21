# Proposal

## Why

提交列固定加载 80 条且按固定页长度量，与终端实际可见高度脱节：高终端一页留白、矮终端滚不到底；而且只有按 ↓ 才会触发加载，滚轮滑到底不会拉下一页。

## What Changes

- `git.Repository.ListCommitsPage(ref, skip, n)` 按 `--skip` 分页读取提交历史，无硬上限。
- picker 提交列每页读取当前可见行数（`bodyHeight()-1`）的行数；首次打开加载第一页，光标接近已加载列表底部或滚轮滚到已加载底部时请求下一页，直到历史耗尽。
- 切换分支、修改分支过滤、按 `r` 重载、重置搜索时重置分页（回到第一页，缓存保留但只展示一页）。
- 窗口 resize 变高后若可见行多于已加载行，继续加载补满可见区。
- picker 内 `r` 重新读取分支列表与当前分支提交，保持 picker 打开并尽量恢复光标位置。
- 滚轮在提交列到达已加载底部时触发下一页加载；分支列滚轮行为不变。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `terminal-ui`: ref picker 提交分页按可见高度、滚轮分页、重置规则、`r` 重载键。
- `git-change-list`: 提交分页读取接口。

## Impact

- `internal/git/git.go`: `ListCommitsPage`（`ListCommits` 保留为包装）。
- `internal/ui/picker.go`: 分页状态机、可见行页长、加载/重置/缓存逻辑、`pickerReload`。
- `internal/ui/model.go`、`pagespec.go`、`textinput.go`、`back.go`、`keymap.go`：分页触发、滚轮、resize、`r` 键与提示。
- 测试 `internal/ui/picker_paging_test.go`、`picker_async_test.go`；README 与规格。
