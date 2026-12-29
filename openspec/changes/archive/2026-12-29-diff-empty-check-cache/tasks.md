# Tasks

## 1. 空内容判定复用

- [x] 1.1 修改 `internal/ui/diff.go` 的 `viewDiff` 空内容判定，优先遍历 `m.diffPlain`（TrimSpace 判定），缺失时回退 `stripANSI` 循环；语义不变。验证：`go test ./internal/ui -run 'Test.*Empty|Test.*Diff'` 通过。
- [x] 1.2 新增回归测试：仅有 `(no changes)` / 空白行（含 ANSI）时显示空态；正常行非空；多次渲染结果一致且行为与旧逻辑一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate diff-empty-check-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
