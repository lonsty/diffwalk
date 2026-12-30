# Tasks

## 1. 实现 commented 过滤

- [x] 1.1 `internal/ui/model.go`：`reviewedFilter` 增加 `filterWithComments`、更新 `next`/`label`；`rebuild()` 的 `keep` 支持该状态。
- [x] 1.2 评论变更点（`applyCreate`/`applyEditRoot`/`applyDelete`/`rereadComments` 后/outdated 重算后）在 `filterWithComments` 下触发 `rebuild`。
- [x] 1.3 `internal/ui/tree.go` `emptyTreeLines`、`internal/ui/keymap.go` 文案更新；README 键位/说明通过 keymap 源同步。

## 2. 测试与校验

- [x] 2.1 更新 `internal/ui/tree_base_cache_test.go` 参考实现；新增 `internal/ui/tree_commented_filter_test.go` 覆盖循环、过滤、组合、空态、标题/提示、评论变化刷新。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate tree-review-filter-and-keys --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
