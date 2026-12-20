# Tasks

## 1. 实现

- [x] 1.1 在 `internal/ui/comment_card.go` 实现按词换行的 `wrapCommentLines`（空格优先、长词硬断、保留原始换行、行宽不超限），新增 `comment_card_test.go` 或现有测试覆盖英文长句断在词边界、长单词硬断、宽字符与引用块前缀
- [x] 1.2 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 并修复受影响的断言

## Workflow follow-up

- 按 `solo-project-workflow` 执行 `/code-review`、修复发现并重跑 CI。
- 归档 `word-wrap-comment-cards` 后 squash 合并到 master 并清理 worktree。
