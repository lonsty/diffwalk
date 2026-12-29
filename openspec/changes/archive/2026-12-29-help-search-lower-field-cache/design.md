# Design

## Context

`helpEntryMatches(e keyEntry, query string) bool` 构造 fields=[Keys,Long,Short]+Notes 后 `helpMatch(query, fields...)`，其中 `helpMatch` 每次循环 `strings.ToLower(f)`。`helpKeymapLinesFor(query)` 对每个 section 遍历全部 `keymap`（O(sections × entries) 且每项重新匹配）。`helpMatch` 也用于 `repoStatusLegendFor` 的 legend 行（少量、可保持现逻辑或共享预规范化）。

## Goals / Non-Goals

**Goals:**

- 帮助搜索每次查询不再对静态键表条目字段做 ToLower。
- 匹配结果完全一致（帮助页行、no-match）。

**Non-Goals:**

- 不改帮助页布局、滚动、缓存（helpCache 已 keyed by query/width/theme 负责整页结果缓存；此项针对 miss 时的过滤成本）。
- 不改 legend 内容。

## Decisions

- 定义包级预计算：`type keyEntrySearch` 存 `lower []string`（Keys/Long/Short/Notes 的小写序列），`var keyEntrySearchLower = buildKeyEntrySearchLower()`（包初始化一次，依赖 keymap 已初始化）。`helpEntryMatches` 用 `helpMatchLowered(strings.ToLower(query), searchLower)`: 对每个字段 `strings.Contains(field, ql)`。
- 也可把 query ToLower 提到 `helpKeymapLinesFor` 循环外避免每条目重复 ToLower(query)：`ql := strings.ToLower(q)`，`entryMatchesLowered(e, ql)`。这是明显的每按键 O(entries) 重复 ToLower(query)，顺手优化。
- 备选：在 helpKeymapLinesFor 外层把 q 转一次再传；实现时让 `helpMatch` 保持原接口给 legend 使用。

## Risks / Trade-offs

- [keymap 静态] → 包级初始化一次，测试不改 keymap。
- [字段集合一致性] → 构建函数与 helpEntryMatches 用同一个字段拼接逻辑，防漂移。
