# Tasks

## 1. 实现

- [x] 1.1 `cmd/diffwalk/comment_send.go`：`cmdSessions`、`cmdSend`、目标解析、副本写入与 JSON 形状。
- [x] 1.2 `cmd/diffwalk/comment.go`：`run` 分发 `sessions`/`send`，`commentUsage` 更新。
- [x] 1.3 README 更新两子命令说明。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_send_test.go`：会话列表/过滤/JSON/错误、发送成功/帧内容/副本、dry-run、无匹配/多匹配/not sendable/无评论。
- [x] 2.2 CI 等价检查 + `openspec validate comment-cli-send --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
