# Tasks

## 1. 实现 --text 过滤

- [x] 1.1 `cmd/diffwalk/comment.go`：`addMulti` 支持 text 整值；`validateTextFilters`、`cliTextMatches`、`filterCommentsByText`；接入 list/export/summary/resolve --all，显式 ID 拒绝；usage 文案。
- [x] 1.2 README `Comment CLI` 用法块与说明补充 `--text`。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLITextFilter`。
- [x] 2.2 CI 等价检查：gofmt、vet、vet -tags preview、`env -u NO_COLOR go test -race ./...`、build。
- [x] 2.3 `openspec validate comment-cli-text-filter --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
