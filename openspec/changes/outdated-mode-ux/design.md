# Design

## Context

现状态（change `reattach-pre-attach-mouse` 之后）：

- `outdatedTargets(path)` 仅收集 `!c.Resolved && m.isOutdated(path, id)`，因此 `x` 标记 resolved 的 outdated 评论立即离开模式循环且无其他入口可见。
- `updateReattachKey` 中光标移动仅调用 `preAttachFollow()`：只有已经处于预挂载态时才让预览跟随；键盘首次移动不进入预挂载，按 `Enter` 走 `commentAtCursor()` 直接挂载；鼠标单击调用 `setPreAttach`、双击调用 `confirmReattachTarget`。
- 信息卡 `reattachInfoCardLines` 与预览卡 `preAttachCardLines` 的引用行都硬编码为 `"orig: " + quote`（Dim 色）。
- 相关函数：`startReattach`、`currentOutdatedIndex`、`finishOutdatedAction`、`confirmReattachTarget`、`preAttachAllowed`、`setPreAttach`、`preAttachFollow`、`reattachInfoCardLines`、`preAttachCardLines`、`reattachSummary`；渲染 `viewDiff`、`rebuildDiffDisplay`、`commentBoxTop/Bottom/Row`、`dashedBoxTop/Bottom/Row`；主题色 `CommentBorder/CommentMeta/CommentFg/CommentBg/CommentFold/Dim/Faint`。

## Goals / Non-Goals

**Goals:**

- 键盘与鼠标的挂载路径统一为「定位可评论行即预挂载，`Enter` 确认；双击 = 定位并确认」。
- 信息卡/预览卡的原代码引用统一使用 Markdown 引用块风格 `> <quote>`。
- 已解决 outdated 评论留在模式循环，沿用现有已解决样式展示（绿色 `✓ resolved`），不可 attach，可重新打开或删除。

**Non-Goals:**

- 不改变 active/outdated 判定、评论 ID、存储格式、导出/发送过滤。
- 不改变底部状态栏优先级模型（由 `unify-footer-status-bar` 负责）。
- 不增加新的独立列表页或筛选切换键位（已解决评论直接混在循环里）。

## Decisions

### 1. 统一挂载路径

- 预挂载成为**唯一的挂载输入状态**：`updateReattachKey` 每次光标移动后调用统一的 `followCursorPreAttach()`（原 `preAttachFollow` 扩展）：
  - 若当前行可评论、无其他评论冲突且当前评论未 resolved → 设置 `hasPreAttach = true`、锚点为当前行（即使之前没有预挂载），重建显示（会隐藏底部信息卡并显示预览卡）；
  - 否则清除预挂载（不再回到「仅底部信息卡」的中间态），保留模式与底部信息卡（光标在不可评论行时仍显示信息卡）。
- `Enter`：始终走 `confirmReattachTarget(preAttachOld, preAttachNew)`（若 `hasPreAttach`）；若没有预挂载（例如光标停在不可评论行或当前评论已 resolved）按光标行执行校验并提示拒绝（不可评论、已占用、已 resolved）。
- 鼠标：
  - 单击可评论行：移动光标并设置预挂载（与键盘移动一致）；
  - 单击不可评论/已占用行：拒绝提示，保持原预挂载/光标（现有 `preAttachAllowed` 逻辑）；
  - 双击可评论行：定位并直接调用 `confirmReattachTarget`（跳过预览确认阶段但结果等价于「定位 + Enter」）；双击已解决评论：提示不可挂载。
- 初始进入模式时 `startReattach` 设置当前评论但不自动预挂载（光标位置不变，保持底部信息卡）；第一次移动光标（或单击）才进入预挂载，避免进入模式立即出现预览卡抢视线。**决定**：进入模式时若光标所在行正是可评论行，是否立即预挂载？为降低意外挂载，进入时只显示底部信息卡，只有用户主动移动/点击后才预挂载；`Enter` 在无预挂载时仍按光标行直接挂载（兼容快速键盘操作，与 `Enter` = 确认语义一致）。
- 已解决评论：`followCursorPreAttach` / `setPreAttach` / `confirmReattachTarget` 首先检查当前评论 `Resolved`，为 true 时不允许进入预挂载（清除任何预挂载），`Enter`/双击提示 `resolved outdated comment cannot be attached`，不改状态；再按 `x` 可重新打开（与 active 评论一致）后再正常挂载。

### 2. 引用块格式

- 新增纯函数 `quoteBlockLines(quote string, inner int, color string) []string`（或复用 `wrapCommentLines`）：把 `\t` 展开为 4 空格，每行前缀 `"> "`，续行按 `inner` 折行时保留 `> ` 前缀（宽 `inner-2`）；返回的行用 `fg(m.theme.Dim, ...)` 或引用专用色。
- `reattachInfoCardLines` 与 `preAttachCardLines` 将 `"orig: "+quote` 替换为 `quoteBlockLines(...)`；标题仍显示 `was new N`/`was old N`；不改变卡片高度上限逻辑。
- 与导出 `formatComments` 的 `> <quote>` 风格一致。

### 3. 已解决 outdated 留在循环

- 新增 `outdatedAllTargets(path) []string`：收集所有 `m.isOutdated(path, id)`（含 `Resolved`），按 ID 升序。模式循环、`currentOutdatedIndex`、`reattachSummary` 计数改用该列表。
- `outdatedTargets`（未解决）保留给 `startReattach` 优先选择与统计（`!N`、`K outdated` 仍只统计未解决）。
- `startReattach()`：
  - 若存在未解决 outdated → 选第一条未解决（保持现有）；否则若存在已解决 outdated → 选第一条已解决并进入模式（允许重新打开/删除）；两者都无 → 提示无 outdated 评论，不进入模式（`m` 行为文案改为 `no outdated comment in this file`）。
- `finishOutdatedAction(id, notice)`：下一条选择基于 `outdatedAllTargets` 中 `id` 之后的位置（回绕）；若无下一条（循环中全部为已解决？循环仍会选中已解决项，因此不会因「还有已解决」而提前退出）——只有删除或重新打开后列表为空时退出模式。注意：`x` 解决一条未解决评论后它仍留在循环（变为灰显），下一条按顺序切换；若循环里只剩已解决项，模式仍保持（用户可继续查看/重新打开/删除），用 `Esc` 退出。
- 样式：
  - 复用现有已解决评论样式，不新增只读配色：`reattachInfoCardLines` 对 `c.Resolved` 在标题使用 `fg(m.theme.Added, "✓ resolved") + fg(m.theme.Dim, " · "+loc)`（与 `renderCommentCardRow` 的 active 已解决标题完全一致），卡片边框/背景/正文配色保持与普通评论一致；`hasPreAttach` 对已解决评论不会成立（不可预挂载），预览卡无需特殊已解决样式。
  - 一致性决策：`x` 对已解决 outdated 重新打开（toggle）与 active 评论的 `x` 语义一致，复用同一 `toggleCommentResolved` 思路，避免模式内出现第二套 resolved 语义与特例。
  - 已解决评论不渲染在代码行下（outdated 卡片仍不渲染），只在模式信息卡中显示。
- 操作校验：
  - `confirmReattachTarget` / `preAttachAllowed` / `setPreAttach` 检查 `Resolved` 并拒绝；
  - `x` 在模式中改为 toggle：`resolveCommentByID` 改成 `toggleResolveCommentByID(path, id) (resolved bool)`，对 resolved 置 false（重新打开），对未解决置 true；
  - `d` 对两种状态都可用，删除后推进；
  - `s`/`S` 在含已解决评论的列表上循环。
- 计数与导出：不改 `outdatedUnresolvedCount`、`fileOutdatedCount`、`exportableComments` 等（它们已过滤 `Resolved`）。

### 4. 状态栏/提示兼容

- 本次 change 不改 `layout.go` 的状态栏优先级（由 `unify-footer-status-bar` 实现）；模式提示继续通过现有通道更新（若后者先合并，按其键帽上下文 hint 输出）。已解决评论切换到时提示如 `resolved c2` 或状态栏标签含 `✓ resolved`（由信息卡标题体现）。

### 5. 测试与可测性

- `outdatedModeModel` 测试夹具扩展支持 `resolved` 标记参数。
- 新增/更新单测：键盘移动自动预挂载、无预挂载 `Enter`、单击/双击一致、已解决评论不可挂载、`x` toggle、循环含已解决评论、进入模式优先未解决、只有已解决进入模式、已解决样式渲染断言（`theme.Added` 绿色 `✓ resolved` 标题）、引用块 `> ` 渲染断言（不含 `orig:`）。

## Risks / Trade-offs

- [键盘每次移动都触发 rebuildDiffDisplay/ensureVisible，长 diff 性能] → `rebuildDiffDisplay` 为 O(行数)，与现有 `preAttachFollow` 相同数量级；只在可评论行变化/预挂载锚点变化时重建即可优化（比较 old/new 后决定）。
- [进入模式不自动预挂载导致 `Enter` 直接挂载与鼠标单击预挂载的不对称] → 文档与提示明确：`Enter` 总是确认当前光标行/预挂载目标，单击只是提前预览；若需要更严格一致，可改为进入模式即在光标可评论行预挂载（记为可后续调整，不在本次 spec 断言）。
- [已解决评论留在循环可能让 `s`/`S` 与 `finishOutdatedAction` 的「下一条」选择在跳过/解决后困惑] → 统一基于 `outdatedAllTargets` 的位置推进；新增测试覆盖跳过、解决后推进与回绕。
- [已解决样式复用现有实现] → 直接复用 `renderCommentCardRow` 的 `✓ resolved` 绿色标题与 `Dim` 行号标签，不新增主题字段；窄终端下引用块 `> ` 折行需保证宽度不超出 `inner`。

## Open Questions

（无）
