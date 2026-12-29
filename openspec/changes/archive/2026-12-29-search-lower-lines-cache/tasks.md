# Tasks

## 1. 小写行缓存

- [x] 1.1 在 `internal/ui/diff.go` 增加预计算小写 rune 行缓存（加载时构建，查询时复用，缺失时惰性构建），`refreshSearch` 复用其做 matchSpans 并填充 searchHits/searchSpans；重载/关闭/错误路径清空缓存。验证：`go test ./internal/ui -run 'Test.*Search'` 通过。
- [x] 1.2 新增回归测试：查询变化命中行与高亮 span 与旧算法一致（ASCII/中文/大小写混合）；重载内容后搜索反映新行；直接构造 diffPlain 的模型搜索正确。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate search-lower-lines-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
