# Tasks

## 1. 零分配数字写入

- [x] 1.1 `internal/ui/render.go`：`statOf`/`statOfPlain` 改用栈缓冲 `strconv.AppendInt`；新增共享 `writeStatPlain` 与 `statFaint`。
- [x] 1.2 `internal/ui/tree.go`：暗化行使用 `statFaint`；目录行计数标签用单次 builder 构造（保持 fg/bold 字节顺序）。
- [x] 1.3 新增 `internal/ui/render_stat_digits_test.go` 参考对照测试与 benchmark。

## 2. 校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate render-stat-digits-no-alloc --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
