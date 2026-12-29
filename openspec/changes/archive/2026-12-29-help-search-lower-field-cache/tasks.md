# Tasks

## 1. 帮助搜索小写字段缓存

- [x] 1.1 在 `internal/ui/keymap.go` 为 keymap 预计算小写匹配字段（包级初始化），`helpEntryMatches`/`helpKeymapLinesFor` 复用并只对 query ToLower 一次；结果与旧逻辑一致。验证：`go test ./internal/ui -run 'Test.*Help'` 通过。
- [x] 1.2 新增回归测试：大小写混合/中文/Notes 字段命中与旧 `helpMatch` 逐字段结果一致；无匹配仍返回空；helpKeymapLinesFor 过滤行集合与逐字段版本一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate help-search-lower-field-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
