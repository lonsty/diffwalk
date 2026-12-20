# Design

## Context

`repoPickerState` 的 `refreshRows` 已夹紧 `cursor`；但 `repoStartFilter`、`applyRepoFilterKey` 的每次输入/backspace 与 `backSpace` 清除分支均把 `cursor, offset` 归零。过滤后行的节点是重建后的副本，指针地址不稳定，需按稳定标识匹配。

## Goals / Non-Goals

- 目标：过滤前光标记忆与清除后的恢复，与树页过滤行为一致。
- 非目标：不改过滤匹配规则或过滤行布局。

## Decisions

- 在 `repoPickerState` 增加 `filterAnchorRel`, `filterAnchorIsDir`, `filterAnchorRow`, `filterAnchorOK`：`repoStartFilter` 取当前行节点 `Rel`（仓库叶为相对路径，目录为分组 rel，若无则用 `Name`）与 `IsDir`。
- 输入/backspace 只调用 `refreshRows()`（内部 clamp），不再归零 cursor/offset；滚动由既有 `syncAfter` 跟随 cursor 变化。
- 清除时：清空 filter、`refreshRows()`，按 `Rel`（及 IsDir）在 rows 中查找，找到设 cursor + `syncRepoViewport()`；否则回退 `clamp(filterAnchorRow, 0, len(rows)-1)`，再同步视口。`backStep` 的保留过滤清除分支复用同一 helper。

## Risks / Trade-offs

- 分组目录 rel 在 `filteredRepoNodes` 的拷贝中保留；匹配时同时比较 IsDir 避免与同名仓库冲突。
