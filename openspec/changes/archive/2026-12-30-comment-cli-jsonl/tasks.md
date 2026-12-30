# Tasks

## 1. 实现

- [x] 1.1 `cmd/diffwalk/comment.go`：`cmdList`/`cmdSummary` 的 `--jsonl` 解析、互斥校验、逐行编码。
- [x] 1.2 `commentUsage` 与 README 说明。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 JSONL 测试。
- [x] 2.2 CI 等价检查 + `openspec validate comment-cli-jsonl --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
