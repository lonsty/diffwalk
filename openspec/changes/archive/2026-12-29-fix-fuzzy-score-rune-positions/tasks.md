# Tasks

## 1. 按 rune 修复模糊匹配

- [x] 1.1 修改 `internal/ui/picker.go` 的 `fuzzyScore` 为 rune 切片索引匹配与计分。验证：`go test ./internal/ui -run 'TestFuzzyScore|TestPickerFuzzySearch'` 通过。
- [x] 1.2 扩充 `TestFuzzyScore` 与 `TestPickerFuzzySearch` 的非 ASCII 用例（中文/重音分支名匹配、顺序与连续优先排序）。验证：测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate fix-fuzzy-score-rune-positions --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
