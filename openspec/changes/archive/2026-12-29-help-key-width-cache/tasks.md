# Tasks

## 1. 帮助键列宽缓存

- [x] 1.1 在 `internal/ui/keymap.go` 将 `helpKeyWidth()` 改为基于静态键表一次预计算缓存，返回与旧逻辑一致。验证：`go test ./internal/ui -run 'Test.*Help'` 通过。
- [x] 1.2 新增回归测试：缓存值与逐次扫描结果一致；帮助页不同宽度渲染对齐输出与旧逻辑一致；重复调用值稳定。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate help-key-width-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
