# Design

## Context

现状（均为可观察差异）：

- tree 过滤：`handlePageKey` 在共享键前直接拦截 `filterMode` → `treeFilterKey`。`unicode.IsPrint` 单 rune 输入、`Enter` 保留退出、`Esc` 清空退出、`?` 是字符。`q` 也是字符。
- diff 搜索：`diffPage.Keys` 先匹配 `searchMode && ASCII` 追加；`Esc` 由 `backStep` 清空；`Enter` 在 `updateDiff` 中保留高亮退出；`Backspace` 在 `updateDiff`。`?` 靠 `handlePageKey` 的 `!m.diffSearching()` 特判才不打开帮助；非 ASCII 与多 rune 粘贴不进查询。
- ref picker 搜索：`updatePicker` 开头 `p.searching && ASCII` 追加；`Esc` 由 `backStep` 清空；`Backspace` 在 `updatePicker`；`Enter` 直接选中行（没有“接受查询”语义）；`?` 会走到 `handlePageKey` 打开帮助；多 rune/Unicode 不进查询。
- header `n` 输入：`activeModal()` 返回 `modalHeader`，`handleQuickNKey` 只接数字/Backspace/Enter/Esc，其他键先失焦再把键下传页面。`?` 会失焦后打开帮助（当前行为与“失焦下传”一致）。

## Goals / Non-Goals

**Goals:**
- 单一文本输入处理与判定（`textInputActive()` + 统一 `textInputKey` 助手）覆盖四个入口。
- Unicode（`unicode.IsPrint`）与多 rune 粘贴在所有输入态一致。
- `?` 不再打开帮助（输入态下是字符或被失焦规则处理）；数字 quick action 不在输入态触发。
- 输入态纳入 `activeModal()` 的单一优先级解析；`backStep` 只负责 `Esc` 清空与已保留过滤/搜索的清除。
- 输入态下鼠标点击页面行不移动光标/不打开编辑器，只让输入失焦并保留查询（与 header 输入一致）；wheel 仍滚动。
- picker 搜索支持“接受查询”（见 Decisions），`Enter` 在搜索输入态先退出输入态保留过滤，再次 `Enter` 才选中行——与 diff 搜索 `Enter` 保留高亮语义统一。

**Non-Goals:**
- 不改造评论编辑器的独立输入实现（它已完整处理粘贴/Unicode/按键隔离，且有自己的弃写确认；只复用 `isPrintableInput` 判定保持一致）。
- 不改 header `n` 输入只接受数字的校验语义（`quickNError` 仍由 `Enter` 调用）。
- 不处理 `keymap-driven-dispatch`（下一 change）。

## Decisions

### 1. `textInputActive()` 统一判定
在 `textinput.go` 提供：

```
func (m model) textInputActive() bool // tree.filterMode || diff.searchMode || picker.searching
func (m model) textInputOwner() textInputKind // treeFilter | diffSearch | pickerSearch | headerN | none
```

`activeModal()` 在确认/编辑器/outdated/help 之后、header 之前加入 `modalTextInput`（`headerN` 保持 `modalHeader` 或按需统一为 `modalTextInput` 的变体；本 change 把 `hdr==headerEditing` 视为 `modalTextInput` 的 `headerN` 分支，优先级与原来一致：help 之后、页面之前）。`pointerModal()` 不阻塞输入态（鼠标点击按失焦规则处理，滚轮照常）。

### 2. 统一输入应用函数
```
func (m model) applyTextInput(k string) (tea.Model, tea.Cmd, bool)
```
- 对 `treeFilter`：`unicode.IsPrint` 单 rune（含多 rune KeyMsg 的逐 rune 追加）追加到 `m.filter` 并 `rebuild()`；`Backspace` 删末 rune；`Enter` 退输入保留；`Esc` 清空退出。
- 对 `diffSearch`：追加到 `m.searchQuery` 并 `refreshSearch(true)`；`Backspace` 删末 rune 并刷新；`Enter` 退输入保留高亮；`Esc` 清空退出。
- 对 `pickerSearch`：追加到 `p.filter` 重新过滤并 `loadCommits()`；`Backspace` 删末 rune；`Enter` **退出输入态并保留 filter**（与 diff 搜索一致；不选行）；`Esc` 清空退出。
- `headerN` 保持 `handleQuickNKey`，但改由该入口分派；非数字键的失焦下传规则不变。

`model.dispatchKey` 在 `handleKey` 入口把 `activeModal()==modalTextInput` 路由到 `applyTextInput`，保证 `activeModal()` 文档与行为一致；`handlePageKey` 中原有的 `filterMode` 拦截删除。

### 3. `?` 与 quick 数字
- 输入态下 `?` 是普通可打印字符：tree/diff/picker 输入都追加进查询；`headerN` 保持失焦下传（数字输入中 `?` 不是有效字符，失焦打开帮助是既有行为，保持）。
- quick action 数字：`handlePageKey` 中 `tryQuickKey` 只在 `textInputActive()==false` 时调用（当前 tree 靠 filterMode 拦截；扩展到 diff search / picker search 也一致——picker 搜索里数字本来就不能触发 quick，因为 picker 无 quick actions）。

### 4. 鼠标失焦
`handleMouse` 在 `isPress` 前检查 `textInputActive()`：若点击落在 body 列表区（非 header chips/quick），调用 `m.blurTextInput()`（退输入态但保留查询/过滤），消费该次点击，不触发行点击/双击；滚轮照常滚动（通过 `isWheelMsg` 放行）。与 `handleQuickMouse` 的 header 失焦逻辑合并为同一 `blurTextInput` 调用。

### 5. `backStep` 调整
`backStep` 中 diff/picker/tree 的“清空查询/过滤”分支继续保留，覆盖 `Enter` 接受后（输入态已退出但查询仍在）的情形；输入态活跃时 `Esc` 先由 `applyTextInput` 处理（先于 `backStep`），避免两次处理。`textInputActive()` 仍在 `backStep` 判定 `q` 是否为字符时使用。

## Risks / Trade-offs

- [picker 搜索 `Enter` 语义变化] 原来 `Enter` 直接选中行；新语义第一次 `Enter` 只退出输入并保留过滤，第二次才选中。属于有意的统一，测试 `TestPickerFuzzySearch` / `TestPickerSelectBranchAndReload` 需检查是否受影响（后者不处于 searching 态，不受影响）。→ 更新相关测试并在 README/帮助说明。
- [现有测试直接设置 `searchMode`/`searching` 字段] 字段保留但行为经新入口；逐一跑测试确认。
- [模态优先级列表变化] `TestActiveModalResolvesPrecedence` 需要加入 `modalTextInput` 断言。

## Migration Plan

apply 后跑全量测试与 vet；归档并 squash 合入 master。
