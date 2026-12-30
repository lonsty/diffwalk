# Tasks

## 1. scopes 子命令

- [x] 1.1 `cmd/diffwalk/comment.go`：实现 `cmdScopes`（`--json` 文本/JSON 输出）、接入 `run`、更新 `commentUsage` 与 `cmd/diffwalk/main.go` 顶层 `--help` 行；`README.md` Comment CLI 补充用法与说明；`internal/store/store.go` 在评论写事务内更新 `scopes.updated_at` 并在 `ListScopes` 加稳定次序。
- [x] 1.2 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIScopes*`：空仓储文本/JSON、多个范围顺序与字段、参数错误、只读。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate comment-cli-scopes --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
