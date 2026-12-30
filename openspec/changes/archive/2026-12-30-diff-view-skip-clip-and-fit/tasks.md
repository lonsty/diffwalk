# Tasks

## 1. 复用宽度与预计算空内容

- [x] 1.1 `internal/ui/style.go`：新增 `fitWidthW(s, width) (string, int, bool)`，`fitWidth` 包装它。
- [x] 1.2 `internal/ui/diff.go`：`viewDiff` 中高亮行用 `fitWidthW` 并据此跳过 `clip`；普通行保留 `clip`；`diffState` 增加 `diffHasContent` 由 `applyDiffLoaded` 预计算。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/diff_view_skip_clip_test.go`：旧逻辑参考对照，覆盖行状态/宽度/搜索/折叠；benchmark 对比。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate diff-view-skip-clip-and-fit --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
