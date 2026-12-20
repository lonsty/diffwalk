# Design

## Context

`openDiff` 不修改树光标；`gotoAdjacentFile` 虽设置 `m.cursor = positions[nx]`（文件行位置），但 `closeDiff` 不重新定位。`treeOpen`/鼠标双击打开时树光标已在目标行。需要统一的辅助函数：按路径在 `m.rows` 中找到非目录文件行索引并同步树视口。

## Goals / Non-Goals

- 目标：`closeDiff` 与 `J`/`K` 后树光标落在当前 diff 文件行。
- 非目标：不改动树光标在树页上的其他导航行为。

## Decisions

- 新增 `syncTreeCursorToDiff()`：在 `m.rows` 中查找 `r.Node != nil && !r.Node.IsDir && r.Node.File != nil && r.Node.Path == m.diffPath` 的行；找到则设置 `m.cursor` 并调用 `m.syncViewport()`；找不到保持原光标。
- 在 `closeDiff` 开头（在清空 `m.diffPath` 之前）调用它；`gotoAdjacentFile` 已设置 cursor，但改为调用同一辅助函数以保证 offsets 同步（`syncAfter` 在树页外不会同步树视口，返回后需要 offset 正确）。
- `closeDiff` 仍重置 diff 状态；树视口通过 `syncViewport` 立即更新，返回树页时光标可见。

## Risks / Trade-offs

- 若 diff 期间过滤/重建改变了树行列表，找不到当前文件时保持原光标（安全回退）。
