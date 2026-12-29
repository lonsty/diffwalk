# Tasks

## 1. 过滤结果缓存

- [x] 1.1 在 `internal/ui/picker.go` 的 `pickerState` 增加分支过滤缓存与分支列表版本字段，实现 `visibleBranches` 的缓存读取/计算/失效逻辑（query 或 branches 变化时重算），`newPicker`/`pickerReload` 使缓存失效。验证：`go test ./internal/ui -run 'Test.*Picker'` 通过。
- [x] 1.2 新增回归测试：同一过滤多次调用结果一致且只计算一次（可观测计数或等价断言），修改过滤立即反映、重载 picker 后缓存失效、非 ASCII 分支名结果与无缓存一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate picker-cache-branch-filter --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
