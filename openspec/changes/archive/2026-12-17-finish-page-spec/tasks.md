# Tasks

## 1. 页面声明扩展

- [x] 1.1 在 `internal/ui/pagespec.go` 为 `pageSpec` 增加 `Status func(m model) (text, color string)`、`View func(m model) string` 与 `Chips bool` 字段，并把各页的 loading/错误文案（tree、repo、picker、claude、diff）、视图入口（`viewTree/viewDiff/viewPicker/viewRepoPicker/viewClaudePicker/viewHelp`）与 chips 能力迁入各自声明；`go test ./internal/ui` 编译通过
- [x] 1.2 增加 `underlyingPageSpec()`，让 help 覆盖层复用底层页面的 `Right`/`Chips`；去掉 `helpPageSpec` 与 `claudePageSpec` 中重复的 `m.cur == pageRepo || m.repo == nil` 判断；验证 `TestPageSpecChromeMatchesExpected`、`TestHelpOverRepoPickerHasNoRefChips` 等现有测试通过

## 2. 框架去页面特判

- [x] 2.1 修改 `internal/ui/layout.go`：`View()` 在 `quit`/`width==0` 之后直接调用当前 `pageSpec().View`，去掉 `showHelp` 特判与 `switch m.cur`；`statusBarText()` 先取 `pageSpec().Status`，再显示 `m.notice`（Accent），去掉 `switch m.cur`；运行 `internal/ui/status_test.go` 与全量 `go test ./internal/ui` 通过
- [x] 2.2 修改 `internal/ui/mouse.go`：`hoverChipAt` 与 `handleMouse` 用 `pageSpec().Chips`（保留 `m.repo == nil` 保护）替代三处 `m.cur == pageRepo` 判断；在 `pagespec_test.go` 增加合成声明测试（`Chips=false` 不命中 chips、`Chips=true` 命中），运行 `go test ./internal/ui` 通过
- [x] 2.3 修改 `internal/ui/model.go` 的 `dispatchPageKey`：在调用页面 `Keys` 前先分派当前页面的快捷动作（`tryQuickKey`），并删除 tree `Keys` 中的自调用与重复 `esc` 返回逻辑（抽共享 helper）；更新 `quickpick.go` 注释；验证 `TestQuickBarDigitKeysTreeOnly`、`TestQuickActionKeysUnavailableOnPagesWithoutActions`、`TestQuickBarMouseClickAndHover` 通过

## 3. 集成验证

- [x] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`，并确认 `openspec validate finish-page-spec --strict` 通过
- [x] 3.2 用 `dev_preview` 复核 tree/diff/picker/repo/claude/help 各页 header、状态栏与快捷键行为与改动前一致（含仓库选择页无 ref chips、快捷按钮 `¹²³`）

## Workflow follow-up

- 代码评审通过后，按项目 squash 流程合并到 master。
- 执行 `openspec archive finish-page-spec --yes` 同步 specs 并归档。
