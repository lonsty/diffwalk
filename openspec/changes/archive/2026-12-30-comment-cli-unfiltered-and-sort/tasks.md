# Tasks

## 1. 实现排序选项

- [x] 1.1 `cmd/diffwalk/comment.go`：`sortCommentEntriesBy`、`cliSortKey`、list `--sort`/`--reverse`、summary `--sort`。
- [x] 1.2 `commentUsage` 与 README 补充。

## 2. 测试与校验

- [x] 2.1 `TestCommentCLIListSort`、`TestCommentCLISummarySort`。
- [x] 2.2 CI 等价检查 + `openspec validate comment-cli-unfiltered-and-sort --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
