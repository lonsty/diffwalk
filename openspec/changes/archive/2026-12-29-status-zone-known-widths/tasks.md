# Tasks

## 1. 固定 token 已知宽度与快速计数

- [x] 1.1 `internal/ui/tree.go`：新增 `makeStatusTokenKnown`，`appendStatusTokens` 中 `✓`/`low`/dimmed stat/stat 使用已知宽度构造。
- [x] 1.2 `internal/ui/comment.go`：`fileCommentCounts` 无评论且无 outdated 时快速返回零值。

## 2. 回归测试与校验

- [x] 2.1 新增 `status_zone_known_widths_test.go`：对照 `makeStatusTokenKnown` 与 `makeStatusToken`、`fileCommentCounts` 快速路径与 `comment.Count`、以及 `renderRow` 参考对照；benchmark 对比。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate status-zone-known-widths --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
