# Tasks

## 1. 增量宽度与复用

- [x] 1.1 在 `internal/ui/tree.go` 将 `fitTokens` 改为按令牌宽度 + 分隔符宽度增量计算，循环丢弃时递减。
- [x] 1.2 `renderRow` 计算一次 `zoneFull`/`zoneFullW`，未裁剪时复用，仅裁剪时重新拼接测宽。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/render_row_zone_test.go`：多令牌/窄宽/裁剪场景对照旧 `fitTokens`（join+vw）结果，并对比 `renderRow` 与参考实现输出一致。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 前后对比。
- [x] 2.3 运行 `openspec validate render-row-zone-width-reuse --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
