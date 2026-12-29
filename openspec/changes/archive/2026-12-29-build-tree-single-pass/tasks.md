# Tasks

## 1. BuildTree 单遍扫描

- [x] 1.1 在 `internal/diff/diff.go` 将 `BuildTree` 改为按 `/` 位置切片扫描，去掉 `strings.Split`/`strings.Join`。
- [x] 1.2 保留目录节点查找、排序与 `Annotate`/`VisibleRows` 行为。

## 2. 回归测试与校验

- [x] 2.1 扩展 `internal/diff/diff_test.go`：保留旧 Split/Join 参考实现对照普通与边界路径（空格路径、前导 `/`、`//`、空路径）的树结构与计数；`BenchmarkTreeView` 分配/耗时不劣化。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate build-tree-single-pass --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
