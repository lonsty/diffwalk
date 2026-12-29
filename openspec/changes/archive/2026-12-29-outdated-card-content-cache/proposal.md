# Proposal: 过期处理模式卡片内容按内容缓存

## Why

过期注释处理模式（outdated mode）每帧都会调用 `reattachInfoCardHeight()` → `reattachInfoCardLines(...)`（用于算可见 diff 行数）以及 `viewDiff` 底部的 `reattachInfoCardLines`/`preAttachCardLines`（实际渲染）。`reattachInfoCardLines` 与 `preAttachCardLines` 都会构造标题、调用 `outdatedCardContent`（quote blockquote 换行 + `commentCardBodyRows`；后者虽已按内容缓存，但 quote 的 `quoteBlockLines` 与 `renderCardDivider`/`fitWidth`/fg 样式每次重新计算），同一卡片在一帧内至少计算两遍，且光标/滚动每帧都重算。成熟 TUI 在卡片内容/宽度/主题不变时缓存渲染行（或至少高度）。

## What Changes

- 为 outdated 底部信息卡与 pre-attach 预览卡的渲染行/内容行增加按（注释内容、宽度、主题、位置序号、样式变体）键控的缓存（可复用共享 `cardWrapCache` 或新增共享指针缓存），渲染与高度计算复用缓存结果。
- 内容、宽度、主题、resolved 状态、outdated 位置或图标开关变化后缓存必须失效/键不匹配并重算；输出与旧实现一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 过期处理模式卡片（底部信息卡与 pre-attach 预览卡）按内容/宽度/主题缓存渲染结果，渲染与高度计算不再每帧重复换行与样式拼接，显示不变。
