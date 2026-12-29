# Tasks

## 1. 帮助搜索缓存

- [x] 1.1 在 `internal/ui/model.go` 的 frameState（或 help 状态）增加帮助行缓存（含 query/width/theme 与 lines/noMatch）；`internal/ui/help.go` 的 `helpLines`/`helpTotalLines`/`helpNoMatch` 复用缓存，变化时重算。验证：`go test ./internal/ui -run 'Test.*Help'` 通过。
- [x] 1.2 新增回归测试：查询/宽度不变时多次调用结果与内容一致（并验证缓存命中路径）；查询变化/宽度变化立即重算；无匹配提示与总行数一致。验证：新测试与 `help_search_test.go` 全通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate help-cache-filtered-lines --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
