# Design

## Context

`reattachInfoCardLines(width)` 与 `preAttachCardLines(width)` 每次调用：
- 计算 maxH（依赖 bodyH）、inner、`currentOutdatedIndex(c.ID)`（排序所有 outdated comments）、标题（含 c.ID/pos/OutdatedLocationLabel/Resolved/主题/Icons）；
- `outdatedCardContent(c, inner)`：对 `c.Quote` 做文字替换+tabs 展开+wrapCommentLines+fitWidth+fg，然后 `commentCardBodyRows(&c, inner)`（已共享缓存）逐行 fitWidth/fg 或 renderCardDivider；
- 组装 box 边框行（commentBoxTop/dashedBoxTop/commentBoxRow/dashedBoxRow/Bottom）。
`reattachInfoCardHeight` 调用 `reattachInfoCardLines` 仅取 len；`viewDiff` 同帧再次调用取行；render 每帧重复（Bubble Tea View 每次消息重绘）。

`cardWrapCache` 已是共享指针（model 按值复制），可在其中或新增指针缓存 `outdatedCardCache` 缓存最终 `[]string` lines，key 包含：
- variant（reattach vs preattach）
- inner、maxH、bodyH 相关上限（实际取 maxH 与 inner），width 本身（top/bottom/row 宽度）
- c 的内容指纹（ID、Quote、Messages 内容形状、Resolved、ResolvedBy、UpdatedAt/CreatedAt 等 cardContentKey 已覆盖 Messages/Resolved；补充 Quote 与 ResolvedBy）
- pos 字符串（位置序号含当前 total，会随 outdated 集合变化）
- theme name + Icons 开关 + 是否 Resolved 的颜色映射（theme 包含在 Theme.Name；Icons 影响 commentIcon 前缀）。
- c.ID 已在指纹中用于标题。

由于 M 按值复制且 View 值接收，缓存必须为共享指针（同 cardWrapCache）。

## Goals / Non-Goals

**Goals:**

- 同一帧与连续帧对同一 outdated 卡片重复 `reattachInfoCardLines`/`preAttachCardLines` 只计算一次。
- 行为与输出完全一致。

**Non-Goals:**

- 不改 outdated 交互、位置顺序、卡片布局、commentCardBodyRows 缓存。

## Decisions

- 在 `cardWrapCache` 旁新增 `outdatedCardCache`（共享指针，New/NewRepoPicker 初始化），结构 `map[string][]string`（key -> rendered lines）。key 由 helper `outdatedCardKey(...)` 构造，包含 variant、width、maxH、Icons 开关、theme.Name、pos、c.ID、c.Resolved、c.ResolvedBy、c.Quote、Messages 指纹（复用 cardContentKey(c, inner) 输出）。
- `reattachInfoCardLines` / `preAttachCardLines` 开头查缓存并返回（注意返回切片共享：调用方 `viewDiff` 可能截断 `card = card[:bodyH]` 或直接 append 到 view 但不修改元素；`reattachInfoCardHeight` 仅 len。`content = content[:avail]` 在内部计算前。安全起见返回副本或仅读。为防调用方 append 改底层数组，可在返回时 `cloneLines` 或不必要：viewDiff `card = card[:bodyH]` 不写；view append 只读元素；OK。缓存存储内部切片并返回同切片，文档注明只读。)
- 备选：只缓存 `outdatedCardContent`（内容行）而非整个 lines —— 内容行也便宜且 key 更简单；最终 lines 缓存收益最大（含边框）。采用完整 lines。
- `reattachInfoCardHeight` 可继续调用 lines 取 len（命中缓存 O(1)）。

## Risks / Trade-offs

- [key 漏字段导致陈旧] → 包含所有影响输出的输入：c 全文指纹（cardContentKey + Quote + ResolvedBy + 标题字段）、pos、variant、width、maxH、theme.Name、Icons。测试切换这些验证更新。
- [共享切片被改] → 调用方只读；测试确认无篡改。
- [测试直接构造模型无缓存指针] → 回退逐次计算。
