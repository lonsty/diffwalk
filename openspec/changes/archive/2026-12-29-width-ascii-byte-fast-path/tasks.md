# Tasks

## 1. ASCII 字节快速路径

- [x] 1.1 在 `internal/ui/style.go` 为 `widthOf` 增加纯 ASCII 字节快速路径（含 SGR 转义状态机），非 ASCII 或控制字节回退原 rune 循环。
- [x] 1.2 保持 `vw`、`fill`、`clip`、`rightAlign` 等调用方行为不变。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/width_ascii_fastpath_test.go`：对照旧 rune 参考实现对 ASCII、SGR、控制字节、框线、CJK、PUA、组合字符、emoji 的宽度断言一致；并用 benchmark 记录 `BenchmarkTreeView` 前后。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate width-ascii-byte-fast-path --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
