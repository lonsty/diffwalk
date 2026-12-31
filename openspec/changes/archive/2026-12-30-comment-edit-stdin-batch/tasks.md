# Tasks

- [ ] 1. `internal/store`：新增 `MessageEdit` + `EditMessages` 单事务批量编辑及单测。
- [ ] 2. `cmd/diffwalk/comment.go`：`edit --stdin` JSONL 解析、校验、互斥、批量写入、文本与 `--json` 输出。
- [ ] 3. 更新 `commentUsage`、completion（`edit` 加 `--stdin`）与 README Comment CLI 段。
- [ ] 4. 新增 `comment_edit_batch_test.go` 覆盖成功/默认 seq/重复/错误/互斥/回滚/单条回归。
- [ ] 5. 运行 gates、code review、修复发现，同步 spec（`comment-cli`）并归档交付。
