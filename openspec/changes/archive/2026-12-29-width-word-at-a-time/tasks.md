# Tasks

## 1. 块扫描快速路径

- [x] 1.1 在 `internal/ui/style.go` 的 `widthOfASCII` 中对 text 状态下的 8 字节普通可打印 ASCII 块整块计数，其余走原逐字节分支。
- [x] 1.2 保持 `widthOf`/`vw` 调用方结果不变。

## 2. 回归测试与校验

- [x] 2.1 新增测试对照参考实现在长 ASCII、混合 SGR、控制字节、0x7f、高字节、块边界长度（7/8/9/15/16）上一致。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 与 `BenchmarkWidthOfASCII` 前后对比。
- [x] 2.3 运行 `openspec validate width-word-at-a-time --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
