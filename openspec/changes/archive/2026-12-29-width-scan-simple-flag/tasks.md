# Tasks

## 1. 单次扫描返回 simple 标志

- [x] 1.1 在 `internal/ui/style.go` 将 `widthOf` 拆出 `widthOfSimple(s string) (int, bool)`，扫描同时判定所有 rune 是否 simple（逐类对照旧 `unsafeWidthRune` 语义，含转义内字节）；`widthOf(s)` 保留为其包装。
- [x] 1.2 `lineBuilder.add`/`addColored` 改用 `widthOfSimple` 一次调用，删除 `trackWidth`（并确认 `unsafeWidthRune` 仍被需要或移除）。

## 2. 回归测试与校验

- [x] 2.1 新增测试对照旧参考实现（`refWidthOf` + `unsafeWidthRune` 遍历）在 ASCII、SGR、控制字节、0x7f、转义内多字节、PUA、组合字符、emoji 上 `(width, simple)` 一致，并验证 `lineBuilder.displayWidth` 等价。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 前后对比（约 145µs / 35.2KB / 376 allocs，与旧值 141µs 同一水平；移除的是每段第二次 rune 扫描）。
- [x] 2.3 运行 `openspec validate width-scan-simple-flag --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
