# Tasks

## 1. 引入 scaffoldLines

- [x] 1.1 在 `internal/ui/layout.go` 新增 `scaffoldLines(lines []string) string` 承载原 scaffold 逻辑；保留 `scaffold(body string)` 委托实现兼容。
- [x] 1.2 将 8 个页面视图调用点改为直接传行切片，移除各自的 `strings.Join(..., "\n")`。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/scaffold_lines_test.go`：用相同行切片对比 `scaffoldLines(lines)` 与 `scaffold(strings.Join(lines, "\n"))` 输出完全一致（覆盖行数不足/超出、宽/窄终端、选中与悬停）。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 前后对比。
- [x] 2.3 运行 `openspec validate scaffold-avoid-join-split --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
