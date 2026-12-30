# Tasks

## 1. 实现 comment move

- [x] 1.1 `cmd/diffwalk/comment.go`：抽出 `locateLine`/`anchorConflict` 供 `add` 复用；实现 `cmdMove` 与分发、usage。
- [x] 1.2 README `Comment CLI` 增补 `move`。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIMove`。
- [x] 2.2 CI 等价检查：gofmt、vet、vet -tags preview、`env -u NO_COLOR go test -race ./...`、build。
- [x] 2.3 `openspec validate comment-cli-move --strict` 通过。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
