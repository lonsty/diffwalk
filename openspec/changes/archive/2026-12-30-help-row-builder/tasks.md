# Tasks

## 1. helpRow 单 Builder

- [x] 1.1 `internal/ui/keymap.go`：`helpRow` 改单 `lineBuilder` 拼装（对齐 `helpKeyWidth` 补空格）。
- [x] 1.2 新增 `internal/ui/help_row_builder_test.go` 参考对照测试与 benchmark。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate help-row-builder --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
