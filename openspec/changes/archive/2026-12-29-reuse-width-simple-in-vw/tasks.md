# Tasks

## 1. statOf 单 Builder 构造

- [x] 1.1 在 `internal/ui/render.go` 将 `statOf` 的 `statCounts` 分支改为单个预分配 `strings.Builder` 写入，保留 `statKindOf` 与 `sgrFgOpen` 空颜色语义。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/stat_of_test.go`：保留旧 `refStatOf` 对照各文件/主题组合断言 `(text, width)` 一致。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate reuse-width-simple-in-vw --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
