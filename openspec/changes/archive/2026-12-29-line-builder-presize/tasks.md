# Tasks

## 1. 预分配行构造器

- [x] 1.1 在 `internal/ui/style.go` 增加 `(l *lineBuilder) prealloc(width int)` 方法，按目标行宽预分配 `sb` 容量。
- [x] 1.2 在 `renderRow`、`renderRepoRow`、`renderClaudeRow` 的 `var b lineBuilder` 后调用 `b.prealloc(width)`。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/line_builder_presize_test.go`：对照预分配与零容量构造器在相同写入序列下的输出与宽度一致。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 前后对比。
- [x] 2.3 运行 `openspec validate line-builder-presize --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
