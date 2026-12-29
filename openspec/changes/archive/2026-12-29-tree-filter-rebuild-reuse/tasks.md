# Tasks

## 1. 复用过滤小写路径

- [x] 1.1 在 `changeListState` 增加文件小写路径缓存，在变更列表装载（applyReloadResult/reload）后重建，`rebuild()` 过滤匹配复用缓存并在缓存缺失时懒建。验证：`go test ./internal/ui -run 'Test.*Filter|Test.*Tree'` 通过。
- [x] 1.2 新增回归测试：路径过滤结果（ASCI/非 ASCII/大小写）与逐条 ToLower 结果一致；reload 后新文件参与过滤；缓存缺失（直接构造模型）时仍正确过滤。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate tree-filter-rebuild-reuse --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
