# Design

## Context

前提是 change `reattach-pre-attach-ui` 已实现：`m` 进入 outdated 评论处理模式，`model.reattachID` 指向当前评论，底部信息卡固定占用正文底部行，键位覆盖 `Enter`/`s`/`S`/`Tab`/`x`/`d`/`Esc`，`finishOutdatedAction` 负责挂载/解决/删除后的自动推进。当前模式内 `tea.MouseMsg` 在 `model.update` 中直接返回，鼠标完全不可用。

- `pagespec.go handleDiffMouse` 已实现普通模式的滚轮滚动 3 行、左键选行与双击检测（`m.clickRow`/`m.lastClick`、`doubleClickMs=400`）。
- `diffDisplay` 支持 `isComment`/`isEditor` 行展开；`rebuildDiffDisplay()` 在每个代码行组（`groupEnd`）后展开卡片/编辑器行。
- `diffVisibleRows()` 在模式中返回 `bodyHeight - infoCardHeight`。

## Goals / Non-Goals

**Goals:**

- 模式内支持滚轮浏览、单击预挂载（虚线预览卡）、双击一步挂载、预挂载跟随光标、`Enter`/`Esc` 的确认/取消语义。
- 复用底部信息卡内容生成函数渲染预览卡，仅边框改为虚线并隐藏底部信息卡。

**Non-Goals:**

- 不改变非模式下鼠标行为；不增加拖拽、右键菜单或跨文件跳转。
- 不改变监控/冲突校验规则与持久化格式。

## Decisions

### 1. 预挂载状态

`model` 增加 `hasPreAttach bool` 与 `preAttachOld, preAttachNew int`（按逻辑锚点保存，并排续行与首行等价；锚点在 `diffMeta` 中唯一确定目标行）。

- 进入：`setPreAttach(mt)` 仅当 `mt.commentable` 且无 `anyOtherCommentAtAnchor(path, old, new, reattachID)` 时设置；否则 `setNotice("cannot pre-attach: ...")`（不可评论 `this line cannot be commented`、冲突 `target line already has a comment`）并保持原状态。
- 跟随：`updateReattachKey` 中任何光标移动（`j/k/ctrl+d/ctrl+u/g/G/...`）后，若 `hasPreAttach`：取当前光标 `mt := m.diffMeta[m.diffCur]`；若 `mt.commentable` 且无冲突则更新 `preAttachOld/New`，否则 `clearPreAttach()`。
- 清除时机：`finishOutdatedAction`、退出模式（Esc 普通态）、`openDiff`/`closeDiff`/`resetTransient`、重载/切换文件、`r` 刷新。
- `Esc`：`hasPreAttach` 时只 `clearPreAttach()` 并提示 `pre-attach cancelled`（或清空）；普通态执行原有退出。
- `Enter`：`hasPreAttach` 时先按预挂载锚点定位（由锚点找 `diffDisplay`/`diffMeta` 行并用 `reattachCurrentAt(old,new)` 或临时将 `diffCur` 设为该锚点首行）；普通态按光标行（兼容不单击直接移动光标 + Enter）。
- 处置键 `s/S/Tab/x/d` 在预挂载态：先按普通语义执行（作用于当前评论），执行后清除预挂载（若退出模式自然清除）；`d` 的二次确认保持原样。

### 2. 预览卡渲染

- `rebuildDiffDisplay()` 在 `hasPreAttach` 时找到锚点为 `(preAttachOld,preAttachNew)` 的行组末尾（`groupEnd` 行）之后插入若干 `diffDisplay{codeIdx:i, isPreAttach:true, cardRow, cardRows}` 行；`cardRows` 由 `preAttachCardLines` 计算。
- 行号锚点查找：遍历 `diffMeta` 找到 `commentable && old==preAttachOld && new==preAttachNew` 的首行（其 `groupEnd` 所在位置即插入点；原有 comment 卡片仍在代码行下方，预览卡插入在其后或之前？决定：插入在 group 的 `groupEnd` 行与已有 comment 卡之间，保证紧贴目标行下方）。
- 渲染：`renderPreAttachRow(d, width)`；复用 `reattachCardLines(c, title, width, dashed=true)` 生成内容，虚线字符：顶 `╭┄` 标题 `┄╮`、侧 `┆`、底 `╰┄┄╯`；标题含 `pre-attach c1 · was new 2`。背景沿用 `CommentBg`（不 hover），文字 `CommentMeta`/`CommentFg`/`Dim`。
- `viewDiff()`：`hasPreAttach` 时 `infoCardRows = 0`（不显示底部信息卡），代码视口恢复为 `bodyHeight`，预览卡作为 `diffDisplay` 行随代码滚动。
- 非预挂载时保持 change 1 的信息卡。

### 3. 模式鼠标处理

`model.update` 的 `tea.MouseMsg` 分支：

```go
if m.cur == pageDiff && m.reattachID != "" && !m.showHelp {
    return m.handleReattachMouse(msg)
}
```

放在 `m.editor.open` 返回之后、`handleQuickMouse` 之前，确保不会触发 quick/ref/transient。

`handleReattachMouse(msg)`：

- `Motion`：更新 `hoverRow`（可选，仅用于高亮，不改变预挂载）。
- `WheelUp/WheelDown`：`m.scrollDiff(∓3)`；仅当 `hasPreAttach` 时预览卡随 `diffDisplay` 自动滚动；不改 `diffCur`。
- 左键 press：`vp := m.diffViewport()`；`idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay))`；越界/命中非代码行（`d.isComment || d.isEditor || d.isPreAttach`）忽略。取 `line := m.logicalLine(d.codeIdx)`，`mt := m.diffMeta[line]`。
  - 双击判定：同现有 `idx == m.clickRow && lastClick < doubleClickMs`；但单击预挂载时 `clickRow` 记录 `idx` 会与滚动/重建后的索引不一致——记录 `clickCode = d.codeIdx` 作为双击键更稳定（仍保留 `clickRow` 兼容普通模式）。
  - 双击：校验 `mt.commentable` 与冲突 → 直接调用与 `Enter` 相同的 `confirmReattachAt(mt)`（内部 `reattachCurrent` + `finishOutdatedAction`），不画预览阶段；拒绝则提示并保持。
  - 单击：`m.diffCur = line`、`ensureDiffCursorVisible`；`setPreAttach(mt)`（成功则进入预挂载，拒绝则提示并保持）。
- 不调用 `resetTransient()`（防止清掉 reattachID）。

### 4. 状态栏与页脚

- `statusBarText()`：`hasPreAttach` 时返回 `"pre-attach " + summary + " › Enter attach · Esc cancel"`；否则保持 change 1 的普通模式提示，追加 `click pre-attach · double-click attach`（可简写）。
- `pagespec.go` `Hint()`：`hasPreAttach` 时 `⏎ attach`、`esc cancel`；否则 change 1 模式键位（可选择保留 `s skip` 等，空间有限时按宽度由 `hintGroup` 处理）。
- `help.go` mouse 节补充模式内滚轮、单击预挂载、双击一步挂载说明；README 同步。

### 5. 测试可测性

- `handleReattachMouse` 与 `confirmReattachAt` 独立函数；`preAttachCardLines` 纯函数。
- 测试构造 `tea.MouseMsg`（`tea.MouseActionPress`/`MouseButtonLeft`/`MouseButtonWheelDown`），并利用 `m.clickRow`/`lastClick` 或直接两次 left press 模拟双击；注意 `time.Now()` 时间窗口。

## Risks / Trade-offs

- [双击与单击冲突] → 第一次单击进入预挂载；第二次在阈值内命中同一 `codeIdx` 直接挂载。若第二次窗口外则按单击处理（保持/进入预挂载）。
- [预览卡插入位置与已有评论卡冲突] → 同一锚点不允许其他评论（`anyOtherCommentAtAnchor` 拒绝），故目标锚点不会有 active 评论卡；插入在 groupEnd 之后即可，不会与卡片重叠。
- [滚动/重建后 `clickRow` 索引漂移] → 双击判定改用 `clickCode`（diffLines 索引），滚动不影响。
- [小终端预览卡] → 卡片高度沿用信息卡上限逻辑（`max(3, bodyH-3)`），不保证同时可见时可以滚动查看。

## Open Questions

（无）
