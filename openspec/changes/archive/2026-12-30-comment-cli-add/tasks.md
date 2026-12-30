# Tasks

## 1. 实现 comment add

- [x] 1.1 `cmd/diffwalk/comment.go`：`run` 分发 `add`；实现 `cmdAdd`、unified diff anchor 解析、变更集/行号/blob/重复锚点校验与写入。
- [x] 1.2 更新 `commentUsage` 与 README `Comment CLI`。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIAdd` 覆盖成功（new/context/old/stdin/json/--base --head）、重复锚点、全部参数与状态错误，以及失败不写库。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk`。
- [x] 2.3 `openspec validate comment-cli-add --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`（medium）、修正、同步 delta spec、归档并 squash 到 master。
