# Tasks

## 1. 已读状态过滤

- [x] 1.1 `internal/ui/model.go`：新增 `reviewedFilter` 状态与 `rebuild()` 过滤条件；`emptyTreeLines` 增加过滤空状态。
- [x] 1.2 `internal/ui/tree.go`：`treeFilterReviewed` 切换并 `rebuild()`；`counts()` 反映过滤；标题后缀显示过滤状态。
- [x] 1.3 `internal/ui/keymap.go` 与 `pagespec.go`：新增 keymap 条目与 footer hint；更新 README keymap 块（`UPDATE_README=1`）。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/tree_reviewed_filter_test.go` 覆盖三态循环、可见行、目录计数、标题、空状态、reload 保持与 keymap 同步。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate tree-reviewed-filter --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档及 README/帮助并 squash 到 master。
