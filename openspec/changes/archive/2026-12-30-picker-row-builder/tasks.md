# Tasks

## 1. 列表行 lineBuilder

- [x] 1.1 `internal/ui/repo_picker.go`：`renderRepoRow` 目录/仓库行改 lineBuilder。
- [x] 1.2 `internal/ui/claude_sessions.go`：`renderClaudeRow` 改 lineBuilder。
- [x] 1.3 新增 `internal/ui/picker_row_builder_test.go` 参考对照测试与 benchmark（`BenchmarkRenderRepoRow` 18→15 allocs）。

## 2. 回归测试与校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`env -u NO_COLOR go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate picker-row-builder --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
