# Proposal: 评论总览页增加排序循环

## Why

评论总览页固定按 path → 行号 → 创建时间 → id 排序；当范围里评论很多时，评审者常想先看"最近有回复/解决的"（最近活动优先）或"按状态分组、先看未解决的"。CLI 的 `comment list --sort status|updated` 已有这套排序语义，树页也有 `o` 循环排序。本轮为总览页新增排序循环 `o`/`O`（path / status / updated），与 `terminal-ui` 现有 `comment list` 的排序口径保持一致。

## What Changes

- 评论总览页新增排序模式 `path`（默认，path → 行号 → 创建时间 → id）、`status`（open < outdated < resolved，再按 path → 行号 → 创建时间 → id）、`updated`（最新活动在前：UpdatedAt 降序，空时间视为最旧，再按 path/行号）；键位 `o` 正向循环、`O` 反向循环。
- 排序只影响显示顺序：光标停留在同一评论 id（按 id 找回行），不影响状态过滤、`/` 过滤、跳转与行内操作；排序键位进入 keymap 单一来源（帮助页 comments 段、`--help`、README 同步）。
- 页脚仅在非默认排序时追加 `o sort: <label>` 提示（与树页 `treeSortHint` 一致的"默认宽度不变"策略）；标题/徽标不显示排序。
- README 评论总览小节补充说明；spec delta 写入 `terminal-ui`；新增测试覆盖循环与反向、status/updated 顺序、光标按 id 保持、与过滤组合。

## Assumptions

- `status` 排序的 open/outdated/resolved 次序与 CLI `comment list --sort status`（`commentStatusRank`：open=0、outdated=1、resolved=2）一致。
- 排序模式与过滤一样在重新打开总览页时复位为 path，不持久化。
