# Tasks

## 1. 存储范围查询与清理

- [x] 1.1 在 `internal/store/store.go` 增加 `CommentScope(id)`（按当前仓库查 `scope_key`，缺失返回 `ErrCommentNotFound`），移除未使用的 `Reattach`、`readOnly`、`homeDir` 字段；在 `internal/store/store_test.go` 增加跨仓库查询测试
- [x] 1.2 在 `cmd/diffwalk/comment.go` 的 `cmdShow` 接受 `--scope/--base/--target/--compare` 标志，使用 `CommentScope` 与 `outdatedMap` 计算 `scope`/`outdated`/`outdatedUnknown`，文本输出增加 `scope:` 与 `(outdated)` 标记
- [x] 1.3 在 `cmd/diffwalk/comment_test.go` 增加测试：当前范围 outdated 的评论 `show --json` 给出真实 `outdated=true` 与 scope；其他范围的评论返回 `outdatedUnknown=true`

## 2. 验证

- [x] 2.1 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 确认无回归

## Workflow follow-up

- 按 `solo-project-workflow` 执行 `/code-review`、修复发现并补齐回归测试，再重跑 CI。
- 归档 `show-comment-scope-and-outdated` 后 squash 合并到 master 并清理 worktree。
