# Tasks

## 1. 实现

- [x] 1.1 `internal/store/store.go`：`MessageNotFoundError` 与 `UpdateMessage(id, seq, body)`，并在事务内读回线程（含 AddReply/UpdateAnchor/SetResolved）。
- [x] 1.2 `cmd/diffwalk/comment.go`：`edit --seq`、`edit --json`、`reply --json`；usage 与 README。

## 2. 测试与校验

- [x] 2.1 `TestUpdateMessage`、`TestCommentCLIEditReply`。
- [x] 2.2 CI 等价检查 + `openspec validate comment-cli-edit-reply --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
