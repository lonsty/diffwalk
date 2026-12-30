# Tasks

## 1. 实现批量删除

- [x] 1.1 `internal/store/store.go`：`DeleteCommentsMany`（原子事务、`MissingCommentError`、返回 scope 列表）。
- [x] 1.2 `cmd/diffwalk/comment.go`：`cmdDelete` 多 ID / `--all` 过滤 / `--dry-run` / `--json`；`commentUsage` 与 README 更新。

## 2. 测试与校验

- [x] 2.1 `TestDeleteCommentsManyAtomic`、`TestCommentCLIBulkDelete`。
- [x] 2.2 CI 等价检查 + `openspec validate comment-cli-bulk-delete --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
