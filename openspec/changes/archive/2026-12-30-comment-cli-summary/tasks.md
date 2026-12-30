# Tasks

## 1. 实现 summary 子命令

- [x] 1.1 `cmd/diffwalk/comment.go`：新增 `cmdSummary`、`cliSummary`/`cliCounts`/`cliPathCounts` 类型并在 `run` 注册 `summary`；更新 `commentUsage`；`cmd/diffwalk/main.go` 顶层 usage 子命令列表加入 `summary`。
- [x] 1.2 更新 README `Comment CLI` 命令行块与说明 bullet。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLISummary` 覆盖空范围、多路径多状态、未知 outdated `--scope`、JSON 结构与文本一致性、多余参数退出码 2、不修改数据库。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate comment-cli-summary --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
