# Tasks

## 1. 实现

- [x] 1.1 `cmd/diffwalk/main.go`：`runDebugDiff` 增加 scope/store/comments 只读摘要与文件计数行；`usageTail` 的 `--debug-diff` 说明更新。
- [x] 1.2 复用 `store.ReviewIdentity`/`store.Open`/`comment.Count`/`comment.ComputeOutdated`；blob 获取用现有 git API。

## 2. 测试与文档

- [x] 2.1 `cmd/diffwalk/main_test.go` `TestDebugDiffScopeAndComments`（有评论、无评论、store 不可用、路径排序）。
- [x] 2.2 README `--debug-diff` 说明（如有）更新。
- [x] 2.3 CI 等价检查 + `openspec validate debug-diff-export-summary --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
