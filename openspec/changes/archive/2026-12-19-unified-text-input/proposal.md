# Proposal

## Why

四个文本输入入口各自实现：tree 过滤（`treeFilterKey`，Unicode，在 `handlePageKey` 拦截）、diff 搜索（拆在 `pagespec.go` + `diff.go`，仅 ASCII，`?` 靠特判）、ref picker 搜索（`picker.go`，仅 ASCII，`?` 会泄漏打开帮助）、header 的 `n` 输入（`quickpick.go`，只收数字，未消费键下传页面）。行为、字符集与按键隔离互不一致，`?` 泄漏与 ASCII 限制是实际 bug。

## What Changes

- 引入统一的文本输入处理：同一套规则服务 tree 路径过滤、diff 搜索、ref picker 搜索与 header `n` 输入。
- 输入规则统一：可打印 Unicode 字符（`unicode.IsPrint`，含多 rune 粘贴）进入查询；`Backspace` 删除最后一个 rune；`Enter` 接受并退出输入（保留查询/过滤）；`Esc` 清空并退出输入。`n` 输入保留其既有的数字/校验/应用语义（只接受数字、Enter 应用、Esc 取消）。
- `?` 在所有文本输入态都作为字符输入（或对 `n` 输入按现有“未消费键失焦”规则处理），不再打开帮助页。
- 文本输入态纳入 `activeModal()`/`textInputActive()`：键盘分发、badge/hint、返回阶梯都复用同一判断。
- 文本输入态下鼠标点击（页面/列表区）使输入失焦但保留当前查询（与 header 输入的失焦规则一致），不触发页面行点击动作。
- picker 搜索支持 Unicode；输入多 rune 粘贴时按字符追加。
- 同步更新 `keymap` 文案、README、帮助、`--help` 与 `terminal-ui`/`diff-viewer` 规格；不保留旧输入隔离的兼容行为（如 picker 搜索态 `?` 打开帮助）。

## Capabilities

### New Capabilities

### Modified Capabilities

- `terminal-ui`: 文本输入态的统一规则、模态优先级（输入态）、鼠标失焦规则与键帽提示/徽章同步。
- `diff-viewer`: diff 搜索输入规则纳入统一文本输入（Unicode、`?` 为字符、Enter/Esc 语义不变）。

## Impact

- 代码：新增 `internal/ui/textinput.go`；修改 `internal/ui/model.go`、`internal/ui/modal.go`、`internal/ui/back.go`、`internal/ui/pagespec.go`、`internal/ui/diff.go`、`internal/ui/tree.go`、`internal/ui/picker.go`、`internal/ui/quickpick.go`、`internal/ui/mouse.go`、`internal/ui/keymap.go`。
- 测试：`internal/ui/tree_filter_test.go`、`internal/ui/ui_test.go`、`internal/ui/model_test.go`、`internal/ui/quickpick_test.go`、`internal/ui/chrome_test.go`、`internal/ui/back_navigation_test.go`、`internal/ui/keymap_single_source_test.go` 及新增 `textinput_test.go`。
- 文档：`README.md`。
