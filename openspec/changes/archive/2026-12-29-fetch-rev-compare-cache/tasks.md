# Tasks

## 1. fetch 比较复用 rev 解析

- [x] 1.1 在 `internal/ui/quickpick.go` 抽出 `refreshQuickPicksWithCache() map[string]string`（或等价），`refreshQuickPicks` 调用它；`applyFetch` fetch 后使用该 cache 的 `rev-parse` 结果判定 after base/head，不再重复解析。验证：`go test ./internal/ui -run 'Test.*Fetch|TestQuickPick'` 通过。
- [x] 1.2 新增回归测试：fetch 后 ref 未移动不 reload 且解析次数有上限；fetch 后 ref 移动触发 reload（与现有测试一致）。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate fetch-rev-compare-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
