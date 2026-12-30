# Tasks

## 1. 实现

- [x] 1.1 `internal/store/store.go`：`RootMessageDeleteError`、`DeleteMessage(id, seq)`（校验、删除、刷新 updated_at/scope、回读）。
- [x] 1.2 `cmd/diffwalk/comment.go`：`cmdDelete` 的 `--seq` 模式（互斥校验、错误码、文本与 `--json` 输出）、`commentUsage` 更新。
- [x] 1.3 `internal/comment/export.go`：`delete with:` 提示行；`export_test.go` 同步。

## 2. 文档与测试

- [x] 2.1 README Comment CLI 段与导出说明更新。
- [x] 2.2 `store_test.go` `TestDeleteMessage`；`cmd/diffwalk/comment_test.go` `TestCommentCLIDeleteMessage`。
- [x] 2.3 CI 等价检查 + `openspec validate comment-cli-delete-message --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
