# Tasks

## 1. 实现

- [x] 1.1 `internal/store/store.go`：`DeleteScopes(keys []string) (int, error)` 事务删除 scopes/marks/comments/messages。
- [x] 1.2 `cmd/diffwalk/comment.go`：`cmdScopes` 支持 `--empty`/`--prune`/`--dry-run`/`--as` 与位置参数子集，新增 `cliScopePruneResult`，更新 `commentUsage`。
- [x] 1.3 README `comment scopes` 说明更新。

## 2. 测试与校验

- [x] 2.1 `internal/store/store_test.go` DeleteScopes 用例。
- [x] 2.2 `cmd/diffwalk/comment_test.go` scopes --empty / --prune 用例。
- [x] 2.3 CI 等价检查 + `openspec validate comment-scope-empty-prune --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
