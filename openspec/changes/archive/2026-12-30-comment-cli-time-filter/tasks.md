# Tasks

## 1. 实现

- [x] 1.1 `cmd/diffwalk/comment.go`：`parseTimeFilter`、`filterCommentsByTime`、`validateTimeFilters`。
- [x] 1.2 接入 `list`/`export`/`summary`/`resolve --all`/`reopen --all`/`delete --all` 及显式 ID 拒绝列表；`commentUsage` 更新。
- [x] 1.3 README 说明与命令行示例更新。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go`：解析表驱动、过滤边界、各命令接线与错误用例。
- [x] 2.2 CI 等价检查 + `openspec validate comment-cli-time-filter --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
