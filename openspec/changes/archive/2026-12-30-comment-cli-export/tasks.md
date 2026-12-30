# Tasks

## 1. export 子命令

- [x] 1.1 `cmd/diffwalk/comment.go`：实现 `cmdExport`（flag 解析、范围/评论公共 helper、状态过滤、`--out` 写入），在 `run` 中接入 `export` 并更新 `commentUsage`。
- [x] 1.2 `README.md` Comment CLI 部分补充 `export` 用法；`cmd/diffwalk/comment_test.go` 覆盖成功/错误路径。

## 2. 回归测试与校验

- [x] 2.1 新增 `TestCommentCLIExport*`（对照 `comment.Format`、状态过滤、`--out`、未知状态、空范围）。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate comment-cli-export --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
