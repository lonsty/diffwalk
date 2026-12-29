# Tasks

## 1. 去掉 stripANSI 重着色

- [x] 1.1 在 `internal/ui/tree.go` 的 `diffBar` 中，reviewed/low 分支直接用纯文本 `+`/`-` 拼装后 `faint`，不再 `stripANSI`。
- [x] 1.2 在 `internal/ui/render.go`/`tree.go` 为状态统计提供纯文本形式，`fileStatusZone` 的 reviewed/low 分支用 `faint(plain)` 替代 `faint(stripANSI(stat))`。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/status_zone_plain_test.go`：对照旧实现（保留 stripANSI 路径）验证 `diffBar` 与 `fileStatusZone` 在多组状态/统计/主题下输出一致。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 前后对比。
- [x] 2.3 运行 `openspec validate diffbar-cache-per-row --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
