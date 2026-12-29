# Tasks

## 1. 分隔符按需构造

- [x] 1.1 `internal/ui/tree.go`：`renderRow` 仅在需要 join 多 token 时构造/测量 `sep`；单 token 直接输出 token。
- [x] 1.2 参考对照测试保持通过，benchmark 对比。

## 2. 回归测试与校验

- [x] 2.1 扩展参考测试覆盖单 token 路径（多宽度/主题/图标）；benchmark。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate tree-row-separator-and-scan-reuse --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
