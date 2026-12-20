# Design

## Context

`treeStartFilter` 设置 `filterMode` 并重置 `cursor, offset`；`applyTreeFilterKey` 每次输入/backspace 后调用 `rebuild()` 并重置；`backStep` 清除保留过滤时也重置。`refreshRows()` 已有 `clamp(cursor, 0, len(rows)-1)`。

## Goals / Non-Goals

- 目标：过滤前路径记忆与清除后的光标恢复。
- 非目标：不改动过滤匹配规则；不改动 repo picker 过滤行为。

## Decisions

- 在 `changeListState` 增加 `filterAnchorPath string` 与 `filterAnchorRow int`（仅树过滤用）。`treeStartFilter` 记录当前行节点路径（`m.currentNode().Path`）与 `m.cursor`。
- 输入/backspace 时只 `rebuild()` 让 `refreshRows` 夹紧光标，不再强制归零；`offset` 由 `syncAfter` 的 cursor 变化同步。
- 清除过滤（输入态 Esc、backStep 清除）后：先 `rebuild()`，再按锚点路径在 `m.rows` 中查找文件行，找到则设 `cursor` 并 `syncViewport()`；找不到则恢复 `clamp(filterAnchorRow, 0, len-1)` 并 `syncViewport()`。清空锚点。
- 保留过滤（Enter）后不清空记忆？Enter 后用户继续导航；下一次进入 `/` 会重新记录。Enter 时保留锚点直到清除时使用更符合预期（Esc 清除后回到最初位置）。实现上不在 Enter 时清空。

## Risks / Trade-offs

- 路径查找按 `Node.Path` 匹配文件节点；锚点是目录时按 `Node.Name`? 目录节点没有 Path 字段（TreeNode 有 Path 吗？）需要确认；可存节点名称+深度或用行号回退。实现时以 `TreeNode.Path`（目录也有路径）或行号回退为准。
