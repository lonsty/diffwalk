# Design

## Context

`repoPickerPage.Title` 用 `repoCount(m.rps.tree)` 统计全树；`viewRepoPicker` 渲染时使用 `p.rows`（过滤后由 `filteredRepoNodes` 构建）。`n.RepoCnt` 在过滤时仍来自原始节点（`filteredRepoNodes` 复制节点但未重算 `RepoCnt`；`filteredRepoRows` 使用副本）。

## Goals / Non-Goals

**Goals:**
- 标题与目录计数匹配过滤结果。

**Non-Goals:**
- 不改过滤匹配逻辑、键位或布局。

## Decisions

- 在 `repoPickerState` 增加 `visibleRepoCount()`：遍历当前 `rows` 统计仓库叶节点数；无过滤时等于全树 `repoCount`。
- `Title`：若 `m.rps.filtering()`，显示 `fmt.Sprintf("%d/%d repos", visible, total)`，否则 `%d repos`。
- `filteredRepoNodes` 对复制的目录节点重新计算 `RepoCnt`（叶子计数）；`annotateRepos` 用于未过滤树，过滤树在 `filteredRepoRows` 前用 `annotateRepos` 或递归重算。
- 保持无过滤时输出与现有完全一致。

## Risks / Trade-offs

- [现有测试断言 `6 repos`] → 仅在过滤时改变标题格式。
