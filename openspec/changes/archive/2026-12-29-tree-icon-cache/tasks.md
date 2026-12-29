# Tasks

## 1. 图标缓存

- [x] 1.1 在 `internal/ui/model.go` 的 `changeListState` 增加 `iconCache map[string]string`，`rebuild()` 在文件数变化时重建（存 Icons 存在时的图标）；`internal/ui/tree.go` 的 `renderRow` 通过 helper 读取，Icons 关闭返回空格。验证：`go test ./internal/ui -run 'Test.*Icon|Test.*Row'` 通过。
- [x] 1.2 新增回归测试：缓存图标与 `iconFor(path, true)` 一致；Icons 关闭时仍为空格；reload/rebuild 后新路径图标更新；缓存缺失模型渲染正确。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate tree-icon-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
