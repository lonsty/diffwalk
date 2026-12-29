# Tasks

## 1. 行构造器填充接口

- [x] 1.1 在 `internal/ui/style.go` 为 `lineBuilder` 增加 `StringPadded(width int) string`，在输出前用 `padTo(width)` 补空格。
- [x] 1.2 将 `renderRow`、`renderRepoRow`、`renderClaudeRow` 行尾的 `String()` + `strings.Repeat` 替换为 `StringPadded(width)`。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/line_builder_padded_test.go`：对比 `StringPadded` 与旧 `String()+strings.Repeat` 在短行、等宽、超宽、空 builder、含样式/宽字符时输出一致。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 前后对比。
- [x] 2.3 运行 `openspec validate row-append-padding-in-builder --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
