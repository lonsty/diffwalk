# Tasks

## 1. 无前缀评论 ID

- [x] 1.1 修改 `internal/comment/comment.go` 的 `NewID`/`ValidID` 为 8 位无前缀 base32 并更新注释，调整 `internal/comment/comment_test.go` 校验有效/无效 ID 并验证 `go test ./internal/comment` 通过
- [x] 1.2 更新 README、规格示例与测试中的 ID 示例为无前缀格式（`7k2m6qxa`），确认检索不到旧的 `c7k2m6qxa` 示例

## 2. 卡片回复分割线

- [x] 2.1 在 `internal/ui/comment_card.go` 实现结构化卡片正文行与回复分割线（作者与本地时间、暗色横线、宽度裁剪），更新 `commentCardRows` 高度与 `renderCommentCardRow`，`internal/ui/comment_thread_test.go` 断言分割线存在

## 3. 验证与规格

- [x] 3.1 同步 delta specs 到主规格并确认 `openspec validate --specs` 通过；运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 与两个 build 全部通过

## Workflow follow-up

- 按 `solo-project-workflow` 执行 `/code-review`、修复发现并补齐回归测试，再重跑 CI。
- 归档 `simplify-comment-id-and-card-dividers` 后 squash 合并到 master 并清理 worktree。
