# Tasks

## 1. 实现 --author 过滤

- [x] 1.1 `cmd/diffwalk/comment.go`：新增 `cliAuthorMatches`/`filterCommentsByAuthor`；`cmdList`/`cmdExport`/`cmdResolve`/`cmdResolveAll` 接入 `--author` 解析、校验与过滤；更新 `commentUsage`。
- [x] 1.2 更新 README `Comment CLI` 命令行块与说明 bullet。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIAuthorFilter` 覆盖大小写、可重复 `--author` 与含逗号作者名、status/path 组合、空值/无匹配与提示抑制（预置另一范围）、export 文本/JSON、resolve/reopen `--all` 与显式 ID 拒绝。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate comment-cli-author-filter --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
