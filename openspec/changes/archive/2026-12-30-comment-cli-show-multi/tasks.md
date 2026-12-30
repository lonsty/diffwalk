# Tasks

## 1. 实现多 ID show

- [x] 1.1 `cmd/diffwalk/comment.go`：`cmdShow` 使用 `splitIDArgs`，校验全部 ID 存在后按顺序输出文本块或 JSON 对象/数组；更新 `commentUsage`。
- [x] 1.2 更新 README `Comment CLI` show 行与说明 bullet。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIShowMultipleIDs` 覆盖文本/逗号/JSON 数组/重复去重/缺失 ID 无部分输出/无参数退出码 2/跨范围 `outdatedUnknown`；检查并更新现有 `show` 参数错误断言（如有 `need exactly one`）。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate comment-cli-show-multi --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
