# Design

## Context

`viewDiff` 循环对每个 `diffDisplay` 行调用 `renderCommentCardRow(d, boxW, hovered)`；卡片 body 行分支调用 `commentCardBodyRows(c, inner)`，后者构造 `cardContentKey(c, inner)`（fmt.Fprintf 多次）后查 `cardWrapCache.entries`。同一卡片的每行重复构造同样 key。

## Goals / Non-Goals

**Goals:**

- 一张卡片的 body 行列表每帧只解析/查缓存一次，多行共用。
- 输出完全一致。

**Non-Goals:**

- 不改换行算法、卡片高度或缓存失效键。

## Decisions

- 最小改动选项：给 `diffDisplay` 增加 `cardRowsData []cardBodyRow`? 不行——diffDisplay 在 rebuildDiffDisplay 时构建，其中调用 `commentCardRows` 已取过 rows（一次）；可以把 rows 存进 `diffDisplay`（共享 slice 引用）供渲染使用。但注释折叠/内容在两次 rebuild 之间变化时 rows 可能陈旧（但 `commentCardRows` 也在 rebuild 时按当时内容算高度；如果内容变了 rebuild 要重跑才一致——现有逻辑 rebuild 才更新布局），风险。
- 更安全：在 `renderCommentCardRow` 内不变，但在 `viewDiff` 循环中维护一个小缓存：`lastCard *Comment + lastInner + lastRows`，当当前行 `d.comment == lastCard && inner == lastInner` 时复用 `lastRows` 调 `renderCommentCardRowWithRows`。卡片连续行共享同一 `*Comment` 指针（rebuildDiffDisplay 中 `cc := c; comment = &cc` 每行各自取 &cc，指针不同！），所以用 `d.cardRows`/`cardRow` 相邻且 `d.codeIdx` 相同判断同卡片？`diffDisplay` 里同卡片代码行 codeIdx 相同且 isComment 连续，但一个 codeIdx 只有一个 comment 卡片（折叠/无重复）。可用 `d.comment` 值比较（ID+UpdatedAt）或相邻 `cardRow` 递增且同 `codeIdx`。
- 更干净的改动：把渲染循环中 body 行的 `commentCardBodyRows` 调用提出：`renderCommentCardRow` 签名接受可选的 precomputed rows；在 viewDiff 中 `var cardRows []cardBodyRow; var cardFor *Comment`；遇到 `d.isComment` 且 `d.cardRow > 0 && d.cardRow < d.cardRows-1`：若 `cardFor == nil || cardFor.ID != d.comment.ID || len/内容变化`... 简单按 `d.cardRow == 1` 时取一次 rows，后续 body 行复用；同一卡片的 body 行在 display 中连续且从 cardRow 1 到 cardRows-2。注意 `cardRows` 是卡片总行数（含边框）。在循环外缓存 `cardID string` + `cardRows []cardBodyRow`，当 `d.isComment && d.cardRow == 1` 时 `rows = m.commentCardBodyRows(d.comment, inner)` 存入；`d.cardRow == 0` 重置。
- `renderCommentCardRow` 保留（供其他调用/测试），内部调用 `renderCommentCardRowRows(d, width, hovered, rows)`? 或者新增变体。
- 简化：在 `viewDiff` 中，对 `isComment` 行 `d.cardRow >=1 && d.cardRow < d.cardRows-1` 时用缓存的 `rows`；调用新 helper `m.renderCommentCardBodyRow(d, width, hovered, rows)`（从原函数 default 分支抽出）。
- 注意 hovered bg 逐行不同？同卡片 hovered 仅取决于 `hoverRow == dispIdx+1`，是按行不同，但 body rows 内容相同，`bg` 仍逐行计算。
- test: 现有 comment card cache 测试与渲染测试覆盖；新增测试计数 `cardContentKey` 构造次数？可用包装/计数或验证输出不变。简单测试：比较 `renderCommentCardRow` per-row 输出与 viewDiff 输出中卡片行一致；或加一个测试辅助计数 map 查？不易。可给 `commentCardBodyRows` 加不可见 metrics? 过度。用测试断言多行卡片渲染正确 + 缓存命中。

## Risks / Trade-offs

- [cardRow 1 取 rows 失败/空] → fallback 调用原 `renderCommentCardRow`。
- [卡片行不连续] → body 行都在同一 codeIdx 连续；若顺序异常 fallback 逐行原逻辑（缓存 key 命中仍正确）。
