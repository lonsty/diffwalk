# Tasks

## 1. clickTracker 抽离

- [x] 1.1 `internal/ui/mouse.go` 新增 `clickTracker{key, at}`、`hit(key, now)`、`reset()`；`internal/ui/textinput.go` 或 `mouse.go` 提供 `nowMs()`。新增单元测试覆盖同 key 双击、不同 key、超时、双击后重置。
- [x] 1.2 用 `clickTracker` 替换 tree/diff（`pagespec.go` `handleTreeMouse`/`handleDiffMouse`）、ref picker（`handlePickerMouse`，key 编码 `row*2+col`）、repo picker（`handleRepoMouse`）、Claude 会话页（`handleClaudeMouse`）、outdated 模式（`handleReattachMouse`，key 为 `d.codeIdx`）、header 快捷块（`handleQuickMouse`）的重复检测；删除 `clickRow`/`clickCol`/`lastClick`/`clickCode`/`lastClk`/`quickClickKey`/`quickClickAt` 旧字段。验证：`go test ./internal/ui/` 既有鼠标测试通过。

## 2. 重置点与字段清理

- [x] 2.1 `resetTransient`、`openDiff`/`closeDiff`/`openPicker`/`openClaudePicker`/`finishOutdatedAction`/`updateReattachKey`/`handleConfirmKey` 等重置点改为 `listClick.reset()`/`quickClick.reset()`；`inputState` 字段列表与 `TestModelIsThinShell` 同步。验证：`go test ./internal/ui/ -run 'TestModelIsThinShell|TestReattach|TestEditor'`。

## 3. 文案与整体验证

- [x] 3.1 `keymap.go` `mouse-click` Long 改为 double-click 表述；`UPDATE_README=1 go test ./internal/ui/ -run TestReadmeKeymapUpToDate` 重新生成 README；`keymap_single_source_test.go` 同步。验证：`go test ./internal/ui/ -run 'TestKeymap|TestReadme'`。
- [x] 3.2 更新受影响测试（`editor_test.go`、`reattach_mouse_test.go`、`feature_units_test.go`、`hover_test.go` 等）并新增 `click_tracker_test.go`；运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过。验证：命令退出码 0。
