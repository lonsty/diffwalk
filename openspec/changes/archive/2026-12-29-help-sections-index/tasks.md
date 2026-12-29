# Tasks

## 1. section 预索引

- [x] 1.1 在 `internal/ui/keymap.go` 包初始化按 `HelpSec` 预索引 keymap 下标，`helpKeymapLinesFor` 按索引遍历对应 section 条目；结果一致。验证：`go test ./internal/ui -run 'Test.*Help'` 通过。
- [x] 1.2 新增回归测试：预索引覆盖全部应显示条目且各 section 内顺序与 keymap 顺序一致；查询过滤输出与逐节全表扫描参考实现一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate help-sections-index --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
