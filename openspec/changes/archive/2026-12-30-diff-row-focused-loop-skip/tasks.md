# Tasks

## 1. applyBg 快路径

- [x] 1.1 `internal/ui/render.go`：`applyBg` 增加无 `\033` 行快速路径（单 builder 写 open+line+reset），保留慢路径。
- [x] 1.2 新增 `internal/ui/apply_bg_fastpath_test.go` 参考对照测试与 `BenchmarkApplyBgPlain`/`BenchmarkRefApplyBgPlain`。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 benchmark 前后对比。
- [x] 2.2 运行 `openspec validate diff-row-focused-loop-skip --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
