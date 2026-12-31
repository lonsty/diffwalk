# Tasks

- [ ] 1. `internal/store`：新增 `ReplyInput` + `AddReplies` 单事务批量追加回复及单测。
- [ ] 2. `cmd/diffwalk/comment.go`：`reply --stdin` JSONL 解析、校验、互斥、批量写入、文本与 `--json` 输出（`encodeCLIComments`）。
- [ ] 3. 更新 `commentUsage`、completion（`reply` 加 `--stdin`）与 README Comment CLI 段。
- [ ] 4. 新增 `comment_reply_batch_test.go` 覆盖成功/重复 id/resolve/错误/互斥/回滚/单条回归。
- [ ] 5. 运行 gates、code review、修复发现，同步 spec（`comment-cli`）并归档交付。
