# Tasks

## 1. 实现 edit 子命令

- [x] 1.1 `cmd/diffwalk/comment.go`：新增 `cmdEdit` 并在 `run` 的 switch 注册 `edit`；更新 `commentUsage`；`cmd/diffwalk/main.go` 顶层 usage 子命令列表加入 `edit`。
- [x] 1.2 更新 README `Comment CLI` 命令行块与说明 bullet。
- [x] 1.3 `internal/comment/export.go` 范围头增加 `edit with` 提示行并更新导出测试期望与 README 示例。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIEdit` 覆盖根消息替换、保留回复/状态、stdin、错误退出码、未知 ID 与范围 `updatedAt` 刷新。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate comment-cli-edit --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
