# Tasks

## 1. summary 过滤与文档补齐

- [x] 1.1 `cmd/diffwalk/comment.go`：`cmdSummary` 支持 `--status`/`--path`/`--author` 过滤及与 `list` 一致的校验/错误；更新 `commentUsage`。
- [x] 1.2 README：补 dry-run 命令块/bullet 与 summary 过滤说明（并校对与实现一致）。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLISummaryFilters` 覆盖作者/路径/状态/组合、空值与非法值退出码、未知 outdated 退出码 1、与 list 一致性。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate comment-cli-summary-filters-docs --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
