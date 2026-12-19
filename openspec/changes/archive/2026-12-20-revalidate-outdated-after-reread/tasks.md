# Tasks

## 1. 实现

- [x] 1.1 在 `internal/ui/comment_outdated.go` 的 `confirmReattachTarget` 重读后调用 `revalidateOutdated` 并在当前条目变化时直接返回；在 `updateReattachKey` 的 `x`/`d` 未找到当前条目时调用 `revalidateOutdated`
- [x] 1.2 在 `internal/ui/outdated_mode_ux_test.go` 增加测试：模式中当前评论被外部删除后按 Enter 自动前进/退出，不再停留在旧 ID

## 2. 验证

- [x] 2.1 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 确认无回归

## Workflow follow-up

- 按 `solo-project-workflow` 执行 `/code-review`、修复发现并重跑 CI。
- 归档 `revalidate-outdated-after-reread` 后 squash 合并到 master 并清理 worktree。
