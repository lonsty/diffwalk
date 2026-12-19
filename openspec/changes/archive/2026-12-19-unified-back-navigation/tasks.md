# Tasks

## 1. 统一返回入口

- [x] 1.1 在 `internal/ui` 新增单一返回阶梯解析（如 `backStep()`），按「清搜索查询 → 清树过滤 → 关帮助 → diff 回 tree → picker 回 tree → claude 回上一页 → tree fromPicker 回仓库列表否则退出 → repo 退出」逐级处理；由 `handlePageKey` 对 `Esc` 与 `q` 统一调用，文本输入态（`filterMode`、`searchMode`、`searching`、`headerEditing`）先行处理或保留 `q` 为字符。验证：`go test ./internal/ui/` 既有测试通过。
- [x] 1.2 从 `diffPage.Keys`、`treePage.Keys`、`updatePicker`、`updateClaudePicker`、`updateRepoPicker`、`updateDiff`、`updateTree` 移除重复的 `esc`/`q` 返回分支，并移除 `h`/`←` 的返回职责；outdated 模式的 `updateReattachKey` 让 `q` 与 `esc` 等价。验证：代码中不再有重复返回分支，`go test ./internal/ui/` 通过。
- [x] 1.3 修正 fromPicker 场景：diff 页先回 tree，再次返回才回仓库列表；tree 页有过滤时 `Esc`/`q` 优先清过滤。验证：新增/更新 `internal/ui/review_fix_test.go` 的 `TestDiffEscFromPickerReturnsToList`（两段式返回）与 `internal/ui/tree_filter_test.go` 的 fromPicker + 过滤优先用例。

## 2. 键位表与文档同步

- [x] 2.1 更新 `internal/ui/keymap.go`：新增/改写统一返回条目（`Esc`/`q` 逐级返回），删除已移除的 `h`/`←` 返回别名与旧 `tree-quit`/`picker-quit`/`diff-back` 残留描述，并更新 tree/picker/diff/claude/repo 相关条目的 `Keys`/`Long`。验证：新增测试断言返回条目存在且帮助/`--help` 不含 `h`/`←` 作为返回键。
- [x] 2.2 运行 `UPDATE_README=1 go test ./internal/ui/ -run TestReadmeKeymapUpToDate` 重新生成 README 键位块，并确认 `TestReadmeKeymapUpToDate` 与 `TestKeymapCopyConsistent` 通过。验证：`go test ./internal/ui/ -run 'TestKeymap|TestReadme'` 通过。
- [x] 2.3 更新受影响测试（`internal/ui/keymap_test.go`、`internal/ui/model_test.go`、`internal/ui/outdated_test.go`、`internal/ui/modal_precedence_test.go`、`internal/ui/tree_filter_test.go` 等）以反映统一返回语义，补充 `TestUnifiedBackNavigation` 覆盖阶梯各层与 `h`/`←` 不返回。验证：`go test ./internal/ui/` 全绿。

## 3. 整体验证

- [x] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...`，全部通过且无输出格式问题。验证：命令退出码 0。
