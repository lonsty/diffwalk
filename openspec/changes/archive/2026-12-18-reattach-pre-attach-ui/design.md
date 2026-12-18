# Design

## Context

现状与约束见 proposal.md 的 Why；行为契约见 specs/review-comments/spec.md 与 specs/terminal-ui/spec.md。

- `model.reattachID string` 表示重新挂载模式，`startReattach()` 从 `outdatedTargets(path)`（数字 ID 升序）取第一条；`updateReattachKey(k)` 处理移动与 `enter`/`esc`，`reattachCurrent()` 更新锚点、`Quote`、清除 outdated 标记并持久化。
- `handleKey` 在 diff 页 `reattachID != ""` 且非 help 时拦截所有按键（`Esc` 不走 `backToRepoPickerKey`，其余键可回 repo picker），转交 `updateReattachKey`。`tea.MouseMsg` 在 `reattachID != ""` 时直接 `return m, nil`。
- `x`（resolve）与 `d`（delete）通过 `commentOnLine(m.diffCur)` 只作用于 active 评论；outdated 评论没有任何 resolve/delete 入口。
- diff 视图 `viewDiff()` 固定渲染 `diffRows := m.diffVisibleRows()` 行并交给 `scaffold()` 强制成 `bodyHeight()` 行；底部是 `hintLine`/状态栏。`scaffold()` 会把不足/多余的正文行补齐或截断到 `bodyHeight()`。
- 评论卡片渲染复用 `commentBoxTop(title, loc, width)`、`commentBoxBottom(width)`、`commentBoxRow(content, inner, width, bg)`、`wrapCommentLines`、`fitWidth`、`commentContentWidth(width)`、`commentCardWidth()`；`Comment` 已有 `ID/Old/New/Quote/Text/Resolved`；`commentLocationShort` 只输出 `new N`/`old N`。
- 主题有 `CommentBg/CommentFg/CommentBorder/CommentMeta/CommentHoverBg/CommentLine/Dim/Modified`。
- 键盘输入经 `keys.go` 映射：`tab`、`shift+tab`、`enter`、`esc`、`d`、`x`、`s`、`S` 均可直接用字符串匹配（与 tree.go 的 `shift+tab` 用法一致）。

## Goals / Non-Goals

**Goals:**

- 将 `m` 模式扩展为 outdated 评论处理模式：底部信息卡提供完整上下文（ID、序号、原行标签、原代码引用、正文），支持挂载/跳过/解决/删除四种处置并自动推进下一条。
- 不改变 active 评论操作与既有 reattach 校验/持久化语义。

**Non-Goals:**

- 不实现鼠标交互与虚线预挂载预览（拆分为独立后续 change）。
- 不改变 active/outdated 判定、评论 ID 分配、导出/发送过滤与存储格式。
- 不新增独立 outdated 列表页、不跨文件处理 outdated 评论（仍只处理当前 diff 文件）。

## Decisions

### 1. 模式状态与命名

- 保留 `m.reattachID` 字段 semantics（值非空即处于模式），新增/复用纯函数命名以表达「outdated 处理模式」：保留 `startReattach`（进入语义不变）但 UI 文案与帮助改称 outdated comments / process mode；实现中可新增别名函数 `reattachCount()` 等。
- 模式内维护当前评论序号：`outdatedTargets(m.diffPath)` 为当前文件全部未解决 outdated 评论的升序列表；`currentOutdatedIndex(id)` 找到 `reattachID` 的位置，若当前 id 不在列表中（异常）视为 0；序号显示为 `i/n`（n = len(targets)，i = index+1）。

### 2. 底部信息卡

`viewDiff()` 结构改为：

1. 计算 `bodyH := m.bodyHeight()`。
2. 当 `m.reattachID != ""` 且未处于预挂载（本次无预挂载状态）时，生成信息卡行 `cardLines := m.reattachInfoCardLines(boxW)`（至少 3 行：顶边框、至少一行内容、底边框；上限 `max(3, bodyH-3)` 行，超出截断，保证代码区 ≥3 行）。若 `bodyH < 4`，信息卡直接裁剪到 `max(1, bodyH-1)` 行并代码区保留 1 行。
3. 代码视口高度 `codeRows := bodyH - len(cardLines)`，至少 1；`clampDiffOff` / `ensureDiffCursorVisible` 与 `diffVisibleRows()` 需要一致：引入 `m.diffCodeRows()` = `bodyH - len(m.reattachInfoCardLines(...))` 用于 `viewDiff` 与 `diffOff` 计算（避免渲染与滚动不一致）。为保持改动最小：`diffVisibleRows()` 在模式中返回 `max(1, m.bodyHeight()-m.reattachInfoCardHeight())`；其余调用点（`moveDiffCursor`、`ensureDiffCursorVisible`、`clampDiffOff`、`scrollDiff`）自动生效。
4. 渲染代码行（现有循环，上限 `m.diffOff+codeRows`），然后追加信息卡行，拼成恰好 `bodyH` 行交给 `scaffold()`。
5. 退出模式/重新加载后信息卡高度为 0。

`reattachInfoCardLines(width int) []string` 内容行（`inner := commentContentWidth(width)`）：
- 顶边框：`commentBoxTop(marker, "", width)`，`marker` 用 `fg(m.theme.CommentMeta, commentIcon+" "+shortLocation)`，其中 `shortLocation` 为原行标签：`New > 0` → `was new <New>`，否则 `Old > 0` → `was old <Old>`；标题同时含 `c1 · 1/2`（如 `c1 · 1/2 · was new 2`，用 `CommentMeta` 与 `Dim` 分色可选）。
- 正文行：先一行原代码引用 `orig: <Quote>`（tab 展开为 4 空格，用 `Dim`/`CommentMeta` 上色，按 `inner` 折行）；再评论正文按 `wrapCommentLines(c.Text, inner)` 折行（`CommentFg` 上色）。
- 底边框：`commentBoxBottom(width)`。
- 高度裁剪：若总行数超过 `maxH = max(3, bodyH-3)`，保留顶边框、前面 `maxH-3` 行内容（可加一行 `…` 省略号）与底边框；当 `bodyH <= 3` 时直接用现有代码行与信息卡竞争：`maxH = max(1, bodyH-1)`，至少保留顶边框与底边框（若 `maxH < 2` 只给 1 行摘要）。

注：原行标签用 `was new N` / `was old N`（与 FAQ 一致）。`Quote` 为空时省略原代码行。

### 3. 处置动作与推进

提取 `finishOutdatedAction(id, notice string)`（方法作用域 `*model`）：

1. 清除 `pendingConfirm`；清理 hover/click 状态。
2. 调用 `m.outdatedTargets(m.diffPath)`；若当前 `reattachID` 仍存在且不再在列表中，说明状态推进错误时兜底重选。
3. 若非空：`m.reattachID = targets[0]`（或按顺序保持下一个；由于挂载/解决/删除已把当前评论移出未解决 outdated 列表，`targets[0]` 即下一条剩余评论；如果用户刚跳过其他项，仍需保持原顺序：`targets[0]` 是最小 ID 的剩余未解决 outdated，与「自动加载下一条」一致；跳过动作单独维护选中 id，不调用 finish）。
4. 若为空：`m.reattachID = ""`。
5. `m.rebuildDiffDisplay()`；`m.ensureDiffCursorVisible(m.diffVisibleRows())`。
6. `m.setNotice(notice)`（退出模式时仍显示结果提示）。

动作实现：

- **Enter 挂载**：保留现有校验（`commentAtCursor` 可评论、`anyOtherCommentAtAnchor` 冲突）与 `reattachCurrent()`；成功后 `finishOutdatedAction(id, "reattached "+id+" to "+loc)`（若 `reattachCurrent` 失败保持模式并提示）。
- **s / Tab 跳过**：`targets := m.outdatedTargets(m.diffPath)`；`idx := currentOutdatedIndex`；`next := (idx+1) % len(targets)`；`m.reattachID = targets[next]`；`setNotice("skipped "+oldID+" · "+reattachSummary())`（或简单 `skipped cN`）；重建/保持视图；不修改评论状态。
- **S / Shift+Tab 上一条**：同理 `(idx-1+len)%len`。
- **x 解决**：`c, ok := m.commentByID(m.diffPath, m.reattachID)`；置 `c.Resolved = true`；写回 `m.comments[m.diffPath][id] = c`；清理 `foldedComments[foldKey]`、`outdatedComments[m.diffPath]` 中该 id；`m.persistComments()`；`finishOutdatedAction(id, "resolved "+id)`。注：resolved 后的评论不再计入 `outdatedTargets`（条件 `!c.Resolved && m.isOutdated`）。
- **d 删除**：模式内单独处理二次确认：如果 `m.pendingConfirm == confirmDeleteComment` 且模式仍激活，按下 `d` 删除当前 `reattachID`；否则第一次按下设置 `m.pendingConfirm = confirmDeleteComment`（复用现有 confirmKind 提示 `delete comment? d confirm · any other key cancel`）。需要调整 `handleKey` 中 pendingConfirm 分支：当 `confirmDeleteComment` 且 `reattachID != ""` 时确认键调用 `deleteOutdatedComment(m.reattachID)` 并 `finishOutdatedAction(id, "deleted "+id)`，取消键保持模式（`m.setNotice(armed.cancelNotice())` 已返回 `delete cancelled`）。`deleteCommentAtCursor` 只能删 active，不能复用；新增 `deleteCommentByID(path, id) bool` 删除指定评论（清理 comments/folded/outdated 并持久化）。
- **Esc**：`m.reattachID = ""`、`m.pendingConfirm = confirmNone`、`setNotice("reattach cancelled")`；与现有行为一致。

模式内键隔离：`handleKey` 在模式内把 `i/z/y/Y` 等继续交给 `updateReattachKey` 消费（现实现已保证）；新增 `s/S/tab/shift+tab/x` 在 `updateReattachKey` 内处理，不再落到 `updateDiff`。

### 4. 状态栏与页脚

- `layout.go statusBarText()`：模式中返回 `"outdated " + m.reattachSummary() + " › Enter attach · s skip · x resolve · d delete · Esc cancel"`，其中 `reattachSummary()` 调整为包含序号：`c1 (1/2) "summary"`。
- `pagespec.go` diff 页 `Hint()` 在模式中：
  - 常规：`⏎ attach`、`s skip`、`x resolve`、`d delete`、`esc cancel`（`↑↓ move` 可保留）。
  - 二次删除确认状态由 `pendingConfirm` 在 `statusBarText()` 优先显示（`delete comment? d confirm · any other key cancel`），页脚可继续显示模式键位或切换为 `d confirm · other cancel`；优先沿用现有 pendingConfirm 覆盖状态栏的表现，页脚在 `pendingConfirm == confirmDeleteComment` 时显示 `d confirm`、`other cancel`。
- `help.go`：`m` 行改为 `process outdated comments (reattach, skip, resolve, delete)`，并补充模式键说明行（可加在 diff 节 `row("", "  m mode: Enter reattach · s/Tab skip · x resolve · d delete · Esc cancel")`）。

### 5. 其他一致性

- 进入模式时 `startReattach()` 不变；模式内 `r`、文件切换被隔离（现有模式拦截已阻止）。
- `resetTransient`/`openDiff`/`closeDiff` 清 `reattachID` 时一并清 `pendingConfirm`（确认状态不应跨模式残留）。
- 退出模式（最后一条处置完或 Esc）后 `diffVisibleRows()` 恢复完整 `bodyHeight`，需要 `ensureDiffCursorVisible` 重新计算 `diffOff` 防止残留滚动偏移。
- `reattachCurrent` 成功后的提示改为随 `finishOutdatedAction` 输出；若还有下一条，可附加 `· next c2`（可选，README/测试以最终实现为准，保持 spec 场景中的 `reattached c1 to new M` 前缀）。

## Risks / Trade-offs

- [`diffVisibleRows()` 依赖信息卡高度导致大量既有调用变化] → 信息卡高度计算必须纯函数且无副作用（仅依赖 `m.width`、当前评论内容与 `bodyHeight`），避免在 `viewDiff` 之前/之后不一致；在 `startReattach`、挂载、resolve/delete 后立即 `rebuildDiffDisplay` 并重置 `diffOff` 至合法范围。
- [小终端信息卡可能挤占代码区] → 严格上限 `max(3, bodyH-3)` 且在 `bodyH < 4` 时最少保留代码区 1 行；新增布局测试覆盖 `height=8` 等极小情况。
- [pendingConfirm 与模式交互] → `handleKey` 的 pendingConfirm 分支需先于模式分支判断并在确认/取消后恢复模式状态；测试覆盖 `d` 二次确认、取消与其他键（如 `j`）不触发删除。
- [跳过语义] → 跳过不改变评论状态，仅移动选中；`s` 至最后一条后循环回第一条，避免卡死；状态提示 `skipped cN`。
- [Quote 含 tab/换行] → 渲染前把 `\t` 展开为 4 空格并用 `wrapCommentLines` 按 `inner` 折行，保证宽度与卡片对齐。

## Open Questions

（无）
