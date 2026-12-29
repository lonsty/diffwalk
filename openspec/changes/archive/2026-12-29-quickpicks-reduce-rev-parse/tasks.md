# Tasks

## 1. 减少重复解析

- [x] 1.1 在 `internal/ui/quickpick.go` 为 `computeQuickPicks`/`refreshQuickPicks` 增加单次刷新内的 rev 解析缓存（复用已解析 commit 完成去重、active 判定与 `Resolved` 输入），保持所有快捷项输出语义不变。验证：`go test ./internal/ui -run 'TestQuickPicks'` 全部通过。
- [x] 1.2 新增回归测试：统计一次 `refreshQuickPicks` 的 `rev-parse` 调用次数不超过固定上限（且明显少于原实现），并断言 quick 项/active 与既有行为一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate quickpicks-reduce-rev-parse --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
