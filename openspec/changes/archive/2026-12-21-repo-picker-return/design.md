# Design

## Context

`openRepo` 进入仓库前清空过滤器并执行 `m.rps.cursor, m.rps.offset = 0, 0`，`backToRepoPicker` 返回时不做恢复，光标停在首行。

## Goals / Non-Goals

**Goals:**
- 返回仓库选择器时恢复进入前的节点行与滚动位置。

**Non-Goals:**
- 跨进程重启记忆仓库选择器位置；改变仓库行渲染或状态摘要。

## Decisions

- 在 `repoPickerState` 增加记忆字段（节点 Rel、是否目录、是否有效），在 `openRepo` 清空过滤并 `refreshRows()` 前记录当前节点；`backToRepoPicker` 返回时按 Rel + IsDir 在 `m.rps.rows` 中查找并调用 `syncRepoViewport()`，找不到时使用行号回退并 clamp。
- 复用仓库过滤已有的按 Rel 匹配思路，避免依赖可能变化的行号。

## Risks / Trade-offs

- 再次进入仓库后返回指向同一个进入前的记录；多次切换仓库时以最近一次进入前的节点为准。
