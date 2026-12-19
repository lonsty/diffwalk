# Tasks

## 1. 键位表绑定与分发索引

- [x] 1.1 `internal/ui/keymap.go`：新增 `keyContext`（`ctxNone`/`ctxTree`/`ctxDiff`/`ctxPicker`/`ctxRepo`/`ctxClaude`）与 `keyBinding{Keys []string; Run func(model, string) (tea.Model, tea.Cmd)}`，`keyEntry` 增加 `Ctx`/`Bindings`；为每个页面条目录入规范键串绑定（指向页面动作方法）。
- [x] 1.2 新增 `keyDispatch` 预构建索引与 `m.dispatchContext(ctx, k)`；`pagespec.go` 五个页面的 `Keys` 改为调用 `dispatchContext`；`updateTree`/`updateDiff`/`updatePicker`/`updateRepoPicker`/`updateClaudePicker` 删除 `switch k` 梯子。验证：`go test ./internal/ui/` 既有测试全部通过（行为等价）。

## 2. 页面动作方法迁移

- [x] 2.1 `internal/ui/tree.go`：把各 `case` 提取为 `model` 方法（move/open/reviewed/back/fold/expandAll/goto/lowAttention/filter/nextUnreviewed/ignore/compare/sourceTarget/reload/fetch/export/send），删除 `updateTree` 的 switch。验证：`go test ./internal/ui/` 通过。
- [x] 2.2 `internal/ui/diff.go`：提取光标移动/分页/首尾/搜索命中/文件导航/搜索/hunk/full/compare/sourceTarget/comment/outdated/reload/comment-nav/fold/resolve/delete/export/send 方法，删除 switch。验证：`go test ./internal/ui/` 通过。
- [x] 2.3 `internal/ui/picker.go`、`internal/ui/repo_picker.go`、`internal/ui/claude_sessions.go`：提取各自动作方法（含删除不可达的 `?` 分支），删除 switch。验证：`go test ./internal/ui/` 通过。

## 3. 结构性测试与整体验证

- [x] 3.1 新增 `internal/ui/keymap_dispatch_test.go`：同上下文键串唯一、每个 binding 非空且可解析、每个页面上下文有绑定、表中动作方法对代表键产生预期状态变化、无重复键串。验证：`go test ./internal/ui/ -run 'TestKeymapDispatch'`。
- [x] 3.2 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过。验证：命令退出码 0。
