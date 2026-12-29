# Proposal: 文件树按已读/未读状态过滤（新增功能）

## Why

大变更集下，reviewer 常想只看还没读过的文件，或只回看已读文件来复检。成熟 diff/review 工具（GitHub PR "Viewed" 过滤、Gerrit、Phabricator）都提供按已读状态筛除。当前树页只有 `a` 显示/隐藏低关注文件与按路径过滤，没有按已读状态过滤；`m.counts()` 每次渲染都要遍历全部文件统计（`BenchmarkTreeView` CPU 中 ~2.5%）。

## What Changes

- 新增树页循环过滤状态（三态：全部 → 只看未读 → 只看已读），键 `u` 循环切换、`U` 反向循环（或与文档一致的键位；`keymap` 单一来源更新 help/--help/README）。
- 过滤状态参与 `rebuild()` 可见文件选择、目录计数（目录仅显示过滤后可见文件计数）、`n`/`N` 跳转、`counts()` 标题统计显示当前可见/总数与过滤状态说明（例如 `3/12 files · 2 reviewed · filter: unreviewed`）。
- 过滤无结果时显示专门空状态（仅已关闭低关注或已读过滤导致的空列表，复用现有空状态居中样式，提供清除过滤提示）。
- 过滤状态在 reload 后保持；不持久化到 store；不改变 reviewed 标记与评论功能。
- 更新 keymap 表（help/--help/README 自动同步）、footer 提示（过滤启用时显示 `u filter` 等）。

## Assumptions

- 与现有 `a` low-attention 开关、路径 `/` 过滤可叠加；过滤状态只影响树页显示与计数，不影响 diff 导航 `J/K`（仍在全部文件集上）。
- 默认行为不变（全部）。
