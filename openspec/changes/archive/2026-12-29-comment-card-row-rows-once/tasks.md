# Tasks

## 1. 卡片行列表一次取

- [x] 1.1 在 `internal/ui/diff.go` 的 `viewDiff` 内联卡片渲染循环中缓存当前卡片的 body rows（`cardRow==1` 时取一次），body 行复用；抽出 body 行渲染 helper（`comment_card.go`）。输出与逐行调用一致。验证：`go test ./internal/ui -run 'Test.*Comment|Test.*Card'` 通过。
- [x] 1.2 新增回归测试：多行注释卡片渲染输出与逐行 `renderCommentCardRow` 一致（含 hovered 行、resolved 样式、分隔行/多 message）；内容变化后用新行。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate comment-card-row-rows-once --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
