# Tasks

## 1. 基础树缓存与剪枝

- [x] 1.1 `internal/diff/diff.go`：新增 `PruneTree(base []*TreeNode, keep func(*FileEntry) bool) []*TreeNode`（复用文件节点，新建可见目录节点，保持顺序）。
- [x] 1.2 `internal/ui/model.go`：`changeListState` 增加 `baseTree`/`baseTreeKey`；`rebuild` 按 `m.files` 路径指纹复用/重建基础树后剪枝；`applyReloadResult` 等替换 `m.files` 处失效缓存。

## 2. 回归测试与校验

- [x] 2.1 新增对照测试比较剪枝树与从 `visible` 全量 `BuildTree` 的树签名/Annotate/rows；覆盖 reload 失效、路径变化、Reviewed 切换与过滤组合；benchmark 对比 `BenchmarkTreeReviewedToggle`。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate tree-base-skeleton-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
