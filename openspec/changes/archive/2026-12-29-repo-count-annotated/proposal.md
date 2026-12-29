# Proposal: 仓库选择页标题复用已标注的仓库总数

## Why

`annotateRepos` 在扫描结果安装时遍历树把每个目录子树的仓库数缓存在 `RepoCnt` 上（供行渲染直接读取），但仓库选择页标题的 `TitleSegs` 仍每帧调用 `repoCount(m.rps.tree)` 递归遍历整棵树重新计数。同一棵树的总数已经由扫描安装时的 `annotateRepos` 返回值（或根节点子树计数之和）可得。成熟树视图把派生计数缓存到树构建/变更时而不是每次渲染重算。

## What Changes

- `repoPickerState` 保存仓库总数 `totalRepos`（扫描安装/树变化时更新，如由 `annotateRepos` 返回值设置）；`repoPickerTitle` 使用该缓存值，不再每帧递归 `repoCount`。
- `repoCount` 仍保留供树结构变化处使用或测试；总数在重扫描/新树安装/过滤不改变总数（过滤只改变可见计数）。
- 显示文本与旧实现完全一致（`N repos`、`M/N repos`）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `repo-picker`: 仓库选择页标题的仓库总数复用扫描安装时缓存的计数，渲染不再每帧递归树计数，显示不变。
