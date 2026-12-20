# Design

## Context

`diffPage.Hint`（`internal/ui/pagespec.go:325`）在 `m.diffOutdatedActive()` 且非确认/非预挂载时返回 `hintGroup(outdated-move, outdated-attach, outdated-skip, outdated-prev, outdated-resolve, outdated-delete, outdated-cancel)`。规格第 571 行「普通模式状态栏须提示单击预挂载与双击一步挂载」与场景「模式中鼠标提示」要求这一点，但当前状态栏/页脚均无。

## Goals / Non-Goals

- 目标：普通 outdated 模式页脚出现鼠标说明，满足规格。
- 非目标：不修改键位表（鼠标说明不是键位提示，不应进入 `keymap` 单源表作为 key 列）；不改预挂载态提示；不新增 notice。

## Decisions

- 在 `diffPage.Hint` 的普通 outdated 分支返回 `hintGroup(..., m.hintFor("outdated-cancel")) + "  " + fg(m.theme.Dim, "click pre-attach · double-click attach")`。使用 `fg(Dim)` 与键帽描述一致。
- 宽度裁剪由 `footerLine` 的中间段裁剪处理，徽章和右侧位置读数保持。
- 文本用暗色（Dim），不占用 keycap 样式，避免看起来像键位。

## Risks / Trade-offs

- 增加该段后 100 列宽度下页脚主区可能被裁剪后半部分（`footerLine` 会裁剪中间段）；既有的 `TestFooterBadgeAndTailPositions` 只断言 badge 与 tail 和关键键帽出现，不受影响。窄屏时鼠标说明可能被裁掉，属可接受的回退（键帽优先）。
