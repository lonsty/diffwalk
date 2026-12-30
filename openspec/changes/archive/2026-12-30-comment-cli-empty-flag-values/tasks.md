# Tasks

## 1. 统一空值校验

- [x] 1.1 `cmd/diffwalk/comment.go`：`parseFlagsMulti` 对 `values`（`message` 除外）在赋值处拦截空白值并返回 `flag --NAME needs a value`；更新 `commentUsage`。
- [x] 1.2 更新 README `Comment CLI` 说明。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIEmptyFlagValues` 覆盖各子命令空值标志退出码 2/错误文案/不写库，及 `--message=` 保留既有文案；检查并更新依赖旧空值行为的既有测试。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate comment-cli-empty-flag-values --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
