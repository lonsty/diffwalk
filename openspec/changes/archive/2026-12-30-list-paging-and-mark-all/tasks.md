# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/viewport.go`：`viewport.halfRows()`。
- [x] 1.2 `internal/ui/tree.go` / `repo_picker.go` / `claude_sessions.go` / `picker.go`：各列表页 `*HalfPage` 处理与 `treeReviewedAll`。
- [x] 1.3 `internal/ui/keymap.go`：新增 `tree-review-all`、`tree-half-down/up`、`repo-half-down/up`、`claude-half-down/up`、`picker-half-down/up` 条目。

## 2. 测试与校验

- [x] 2.1 `internal/ui/list_paging_test.go`、`internal/ui/tree_review_all_test.go`。
- [x] 2.2 更新 keymap 分发测试；README 生成与段落补充。
- [x] 2.3 CI 等价检查 + `openspec validate list-paging-and-mark-all --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
