# Tasks

## 1. --path 过滤

- [x] 1.1 `cmd/diffwalk/comment.go`：`list`/`export` 解析 `--path`（multi）、空值报错、路径前缀匹配、空结果跳过 stored scopes 提示、export 过滤后计数。
- [x] 1.2 `README.md` Comment CLI 用法与说明补充 `--path`；`cmd/diffwalk/comment_test.go` 覆盖文件/目录/逗号/无匹配/空值/与 `--status` 组合/export。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate comment-cli-path-filter --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
