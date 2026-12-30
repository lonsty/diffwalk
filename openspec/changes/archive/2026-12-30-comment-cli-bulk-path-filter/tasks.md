# Tasks

## 1. 批量 --path 过滤

- [x] 1.1 `cmd/diffwalk/comment.go`：`resolve/reopen` 解析 `--path`、空值校验、显式 ID 拒绝、`--all` 复用 `filterCommentsByPath`；更新 `commentUsage`。
- [x] 1.2 `README.md` Comment CLI 用法与说明补充 `--path`；`cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIBulkResolvePathFilter`。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate comment-cli-bulk-path-filter --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
