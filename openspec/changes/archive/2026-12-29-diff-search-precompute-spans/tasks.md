# Tasks

## 1. 预计算搜索匹配区间

- [x] 1.1 在 `internal/ui/model.go` 的 `searchState` 增加查询小写与每行匹配区间缓存；在 `internal/ui/diff.go` 的 `refreshSearch` 中一次计算 spans（同时填充 `searchHits`），查询清空/文件切换/diff 重载时清理。验证：`go test ./internal/ui -run 'Test.*Search|Test.*Diff'` 通过。
- [x] 1.2 修改 `highlightLine` 直接消费缓存区间（按 span 切换背景色），行为与原实现一致（当前命中色、普通命中色、monochrome 无 SGR、ANSI 与多字节行）。验证：现有搜索/高亮测试通过。
- [x] 1.3 新增回归测试：同一查询多次渲染当前行高亮与首次一致；修改/清空查询后旧高亮不残留；含 ANSI 与多字节行时高亮 span 位置正确；diff 重载后 spans 随新内容重算。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate diff-search-precompute-spans --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
