# Tasks

## 1. 编辑器按键单次重建

- [x] 1.1 修改 `internal/ui/comment_editor.go` 的 `rebuildEditorDisplay`：先 `syncEditorScroll()`，再 `rebuildDiffDisplay()` 一次，最后 `ensureDiffCursorVisible`；在 `diffState` 增加 `diffDisplayRebuilds` 并在 `rebuildDiffDisplay` 自增。验证：`go test ./internal/ui -run 'Test.*Editor'` 通过。
- [x] 1.2 新增回归测试验证编辑器一次按键与光标移动只触发一次 `rebuildDiffDisplay`，且编辑器高度与编辑器显示行数一致。验证：新测试与 `editor_test.go`、`comment_thread_test.go` 全部通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate editor-single-display-rebuild --strict` 通过，并确认 spec 场景在测试中均有覆盖。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
