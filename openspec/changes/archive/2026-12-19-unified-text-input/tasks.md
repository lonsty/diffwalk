# Tasks

## 1. 统一文本输入核心

- [x] 1.1 新增 `internal/ui/textinput.go`：`textInputKind`（`inputNone`/`inputTreeFilter`/`inputDiffSearch`/`inputPickerSearch`/`inputHeaderN`）、`m.textInputKind()`（回车/树/diff/picker/header 输入态判定）、`m.textInputActive()`、`m.blurTextInput()`（退出输入态保留查询，用于点击失焦）、`m.applyTextInput(k)`（统一字符追加/Backspace/Enter/Esc 处理，按 kind 更新对应查询并触发重建/刷新/过滤加载）；`headerN` 分支委托 `handleQuickNKey`。验证：新增单元测试覆盖四类输入的字符、粘贴、Backspace、Enter、Esc。
- [x] 1.2 `internal/ui/modal.go`：`activeModal()` 在 help 之后、header 之前识别文本输入态（`modalTextInput`），`pointerModal()` 不阻塞输入态；`model.go` 的 `handleKey`/`handlePageKey` 经 `applyTextInput` 统一分派，删除 `handlePageKey` 中单独的 `filterMode` 拦截与 `pagespec.go` 中 diff 搜索的 ASCII 追加段；`back.go` 的 `textInputActive` 改为复用 `textInputKind()`。验证：`go test ./internal/ui/` 中模态与返回相关测试通过。
- [x] 1.3 diff 搜索、tree 过滤、picker 搜索的 Enter/Esc/Backspace 旧分支从 `diff.go`、`tree.go`、`picker.go` 移除或改为委托统一入口；picker 搜索输入态 `Enter` 改为退出输入态并保留过滤，非输入态 `Enter` 仍选中行；picker 搜索 `?`/数字不再泄漏打开帮助或触发快捷键。验证：新增测试断言 picker 搜索 `?` 不打开帮助、第一次 Enter 保留过滤、第二次 Enter 选中。

## 2. 输入态与鼠标、快捷键隔离

- [x] 2.1 `internal/ui/mouse.go`：文本输入态下 `MouseActionPress` 在列表区调用 `blurTextInput()` 并消费（不移动光标/不触发双击），滚轮照常；header 快捷块与芯片点击维持既有规则；`handleQuickMouse` 与页面点击共用失焦。验证：新增测试断言输入态点击列表区后查询保留、输入态退出、光标不变；滚轮仍滚动。
- [x] 2.2 `internal/ui/model.go` 的 `handlePageKey`：`?` 打开帮助的条件覆盖所有文本输入态（输入态内 `?` 为字符）；quick action 数字只在非输入态分发。验证：新增测试覆盖 tree filter / diff search / picker search 中输入 `?`、数字、`q` 不触发帮助/quick/返回。
- [x] 2.3 `internal/ui/pagespec.go`：tree/diff/picker 的 Badge/Hint 使用 `textInputKind()`；picker 输入态徽章显示 `search`，上下文 hint 复用统一的 `search-*` 键帽（`type / ⌫ delete / ⏎ keep / esc clear`）；diff 搜索 hint 保持不变。验证：`TestKeymapHintIDsResolve` 与 footer 测试通过，新增 picker 输入态 badge/hint 断言。

## 3. 文档与测试

- [x] 3.1 更新 `internal/ui/keymap.go` 与 README：说明统一文本输入（`/` 搜索/过滤、Enter 接受、Esc 清除）与 picker 搜索 Enter 语义；`UPDATE_README=1 go test ./internal/ui/ -run TestReadmeKeymapUpToDate` 重新生成 README；确保 `TestKeymapCopyConsistent`、`TestTrackReadmeKeymapUpToDate` 通过。验证：`go test ./internal/ui/ -run 'TestKeymap|TestReadme'`。
- [x] 3.2 更新受影响测试（`internal/ui/tree_filter_test.go`、`internal/ui/ui_test.go`、`internal/ui/model_test.go`、`internal/ui/quickpick_test.go`、`internal/ui/chrome_test.go`、`internal/ui/back_navigation_test.go`、`internal/ui/modal_precedence_test.go`）并新增 `internal/ui/textinput_test.go` 覆盖 Unicode/粘贴、`?` 不泄漏、Enter/Esc、点击失焦、picker Enter 两段语义；`TestModelIsThinShell` 与新字段状态归属同步。验证：`go test ./internal/ui/` 全绿。
- [x] 3.3 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过。验证：命令退出码 0。
