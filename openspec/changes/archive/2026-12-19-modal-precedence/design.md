# Design

## Context

`internal/ui/model.go` 中 `update()` 的 `tea.MouseMsg` 分支、`dispatchKey()` 与 `handleKey()` 各自判断模态：鼠标分支检查 `diffEditorOpen()`、`diffOutdatedActive()`；`dispatchKey` 先检查 `diffEditorOpen()` 再分流；`handleKey` 依次检查 `pendingConfirm`、`diffOutdatedActive()`、`showHelp`、`hdr != headerIdle`。三处的顺序目前一致，但没有共同来源：新增模态时容易只改一处。

## Goals / Non-Goals

**Goals:**
- 定义单一 `modalKind` 与解析函数 `activeModal()`，按键路径统一按它分发；鼠标路径用同一顺序的 `pointerModal()`（编辑器、outdated）。
- `dispatchKey` 的原始按键（含粘贴的多 rune）与 `handleKey` 的普通键走同一模态判定。
- 保持全部既有优先级和每个模态的已有处理逻辑不变。

**Non-Goals:**
- 不改变各模态内部键位处理。
- 不改状态栏/提示逻辑（上一 change 已完成）。
- 不改 header 输入的模糊下传语义（未消费键继续给页面）。

## Decisions

### 优先级枚举
```go
type modalKind int
const (
    modalNone modalKind = iota
    modalEditor   // diff 页评论编辑器（含 discard 确认）
    modalConfirm  // pendingConfirm 二次确认
    modalOutdated // diff 页 outdated 处理模式
    modalHelp     // 帮助覆盖层
    modalHeader   // header 内联输入
)
```
顺序与现有代码一致：`dispatchKey` 编辑器最先；`handleKey` 中 confirm 先于 outdated、outdated 先于 help、help 先于 header。注意现状中 `handleKey` 在 `pendingConfirm` 检查之后才检查编辑器，但 `dispatchKey` 在进入 `handleKey` 前先拦截 `diffEditorOpen()`，所以整体优先级是 编辑器 > 确认 > outdated > 帮助 > header。两者不会同时为真时差异不影响行为：编辑器打开时不会 arm pendingConfirm（`d` 在编辑器里被当文本）。`activeModal()` 按此顺序返回一个值，保证"同时满足"时确定。

### `activeModal` 与 `pointerModal`
- `activeModal()`：`diffEditorOpen()` → `modalEditor`；`pendingConfirm != confirmNone` → `modalConfirm`；`diffOutdatedActive()` → `modalOutdated`；`showHelp` → `modalHelp`；`hdr != headerIdle` → `modalHeader`；否则 `modalNone`。
- `pointerModal()`：编辑器 → `modalEditor`；outdated → `modalOutdated`；否则 `modalNone`（help/header 与鼠标的现有交互——帮助滚动、header 点击——由 `handleMouse` 自身负责，不在此列为阻断模态）。
- `handleKey` 改为 `switch m.activeModal()`：`modalConfirm` 调 `handleConfirmKey(k)`（当前内联在 `handleKey` 的确认分支，提取为方法）；`modalOutdated` 调 `handleOutdatedKey(k)`（含 `backToRepoPickerKey` 逻辑）；`modalHelp` 调现有 `updateHelp` 前先 `resetTransient`；`modalHeader` 调现有 `handleHeaderKey` 且未消费时继续；`modalNone` 走 `?` 与 `dispatchPageKey`。编辑器在 `dispatchKey` 已拦截原始 KeyMsg，因此 `handleKey` 的 `activeModal()` 中 `modalEditor` 分支理论上不可达，可保留为防御回退（`updateCommentEditor`）。
- `update()` 的 `tea.MouseMsg` 分支用 `switch m.pointerModal()`：`modalEditor` 返回 `m, nil`；`modalOutdated` 调 `handleReattachMouse(msg)`；否则走 quick mouse + handleMouse。

### 行为不变的验证
提取 `handleConfirmKey` 和 `handleOutdatedKey` 只是把现有代码块移入方法，逻辑逐行保持；新测试覆盖每个模态的拦截与低层穿透（confirm 取消后不触发页面键、outdated 拦截 `i/z` 但 Esc 回退、help 下的键不影响页面、header 未消费键继续下传、编辑器打开时鼠标不触达 header）。

## Risks / Trade-offs

- 优先级顺序如果与现状有细微出入会导致既有测试失败（`keymap_test.go`、`outdated_test.go`、`chrome_test.go` 等），测试套会立刻暴露。
- `pointerModal` 不包含 help（现有行为是帮助页可滚轮滚动，点击忽略）——保持现状。
- `handleConfirmKey` 中 `diffOutdatedActive()` 判断仍在，动作本身依赖模式上下文。

## Migration Plan

1. `modal.go` 增加 `modalKind`、`activeModal`、`pointerModal`。
2. `model.go` 提取 `handleConfirmKey`、`handleOutdatedKey`，`handleKey` 改为 `switch activeModal()`；`update()` 鼠标分支改为 `switch pointerModal()`。
3. 新增 `modal_precedence_test.go`；全量测试。
