# Design

## Context

`repoPickerPage.TitleSegs` 调用 `repoCount(m.rps.tree)`；`annotateRepos(m.rps.tree)` 已在 `reposScannedMsg` 安装与 `filteredRepoNodes` 构建副本时调用并返回子树计数。根级总数 = `annotateRepos` 返回值，或根节点 `RepoCnt` 之和。

## Goals / Non-Goals

**Goals:**

- 标题渲染 O(1) 取总数，与 `repoCount` 结果一致。
- 扫描安装/新树时更新缓存。

**Non-Goals:**

- 不改树过滤/展开/行渲染；不改 `repoCount` 函数本身。

## Decisions

- `repoPickerState` 增加 `totalRepos int`；在 `reposScannedMsg` 处理中 `m.rps.totalRepos = annotateRepos(m.rps.tree)`（annotateRepos 已返回计数，避免额外遍历）。`repoCount` 仍可用于测试/兜底。
- 为兼容直接构造 `rps.tree` 的测试（未走 reposScannedMsg），`repoPickerTotal()` 若 `totalRepos == 0 && len(tree) > 0` 时回退 `repoCount(tree)`（不写回 value receiver，仅计算）。或在 `TitleSegs` 中使用 helper `m.repoPickerTotal()`。
- `filteredRepoNodes` 构建的副本不影响总数（总数是完整树的总数，标题过滤显示用 `visibleRepoCount()`/总数）。

## Risks / Trade-offs

- [扫描结果为空但旧总数残留] → 安装空树时 annotateRepos 返回 0，赋 0 覆盖。
- [直接构造模型] → helper 回退计算。
