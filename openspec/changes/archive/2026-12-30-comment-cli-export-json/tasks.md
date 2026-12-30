# Tasks

## 1. --count 与 export --json

- [x] 1.1 `cmd/diffwalk/comment.go`：`cmdList` 支持 `--count`（互斥 `--json`），`cmdExport` 支持 `--json` 输出结构化结果并支持 `--out` 原子写 JSON；更新 `commentUsage`。
- [x] 1.2 `README.md` Comment CLI 用法与说明补充；`cmd/diffwalk/comment_test.go` 覆盖 `TestCommentCLIListCount`、`TestCommentCLIExportJSON`。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate comment-cli-export-json --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
