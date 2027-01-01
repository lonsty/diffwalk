# Proposal: 评论概览可见行按帧缓存

## 目标

缓存 comments overview 的 `commentRows()`（排序）与 `commentsVisible()`（文本/状态过滤）结果，使单帧渲染中多处调用（标题 `TitleSegs` 调用 `commentsVisible()` 与 `commentRows()`、`Tail` 再调用一次、`viewComments()` 再调用一次）只计算一次，降低大评论集下每按键/每帧的排序与过滤开销。

## 背景

`internal/ui/pagespec.go` 的 `TitleSegs` 调用 `commentsVisible()`，过滤时还调用 `commentRows()`；`Tail` 与 `viewComments()` 各再调用一次 `commentsVisible()`。每次调用都会把所有评论排序（`sort.SliceStable`）并按需过滤；模型是值拷贝，缓存需以指针共享（沿用 `rangeKeyCache`/`helpCache` 的模式）并在数据或过滤/排序变化时失效。

## 范围

- 在 `commentsState`（或模型内嵌指针缓存）中加入可见行快照缓存（按评论集合修订号/排序/过滤键失效）。
- 所有评论变更（`rereadComments`、toggle resolve、删除、批量操作、重读）使缓存失效。
- 新增性能/一致性测试：计数 `commentsVisible` 计算次数（或验证缓存命中）与行为回归（标题计数、排序切换、过滤、光标）。

## 非目标

- 不改可见行语义与排序/过滤规则本身。
