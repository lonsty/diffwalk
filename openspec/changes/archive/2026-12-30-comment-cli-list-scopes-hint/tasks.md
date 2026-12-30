# Tasks

## 1. list 空结果提示

- [x] 1.1 `cmd/diffwalk/comment.go`：`cmdList` 文本空分支读取 `db.ListScopes()` 输出最多三个范围键提示（无范围时不提示）。
- [x] 1.2 `README.md` Comment CLI 说明补充该提示；`cmd/diffwalk/comment_test.go` 覆盖空库、其他范围存在、`--json` 不变。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过（环境预设 NO_COLOR=1 会禁用主题色导致 UI 颜色测试失败，需 unset 后运行）。
- [x] 2.2 运行 `openspec validate comment-cli-list-scopes-hint --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
