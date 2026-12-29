# Tasks

## 1. 状态 token 宽度记录复用

- [x] 1.1 `internal/ui/tree.go`：新增 `statusToken`/`appendStatusTokens`/`statusZoneJoin`/`statusZoneWidth`/`fitStatusTokenFrom`/`renderRow` 使用记录宽度与 `rightAlignWidth`。
- [x] 1.2 保留 `fileStatusZone`/`joinStatusTokens`/`fitTokens` 行为供测试与其它调用者。

## 2. 回归测试与校验

- [x] 2.1 参考测试 `zone_width_test.go` 与 `status_token_width_test.go` 覆盖 `renderRow` 逐字节对照、token 宽度/join/fit 对照；用现有 `BenchmarkTreeView` 对比前后。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate status-token-width-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
