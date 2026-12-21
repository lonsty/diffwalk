# Proposal

## Why

ref picker 的提交列硬编码只加载分支最近 80 条提交，长历史分支里较早的提交选不到。

## What Changes

- 提交列改成分页加载：先加载一页（80 条），光标移动到加载行末尾附近时按 `--skip` 继续请求下一页，直到历史耗尽，不设固定上限。
- 切回已加载过的分支复用已有缓存；切换分支或过滤后重置分页状态。
- 页脚/列头无额外变化。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `terminal-ui`: ref picker 提交列分页加载规则。
- `git-change-list`: 提交分页读取（`ListCommitsPage`）行为。

## Impact

- `internal/git/git.go`：新增分页读取提交。
- `internal/ui/picker.go`、`internal/ui/model.go`：分页加载、缓存完整性、近底部触发。
- 测试与 README/规格更新。
