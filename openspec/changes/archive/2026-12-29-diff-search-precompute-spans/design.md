# Design

## Context

`highlightLine(line, lineIdx)` 当前每次调用都 `strings.ToLower(m.searchQuery)` 与 `strings.ToLower(m.diffPlain[lineIdx])`，并用朴素前缀扫描构建 `inMatch []bool`。`viewDiff` 对每条可见的 code 行调用它；`refreshSearch` 已遍历 `m.diffPlain` 计算 `searchHits`（`strings.Contains(strings.ToLower(pl), q)`）。

## Goals / Non-Goals

**Goals:**

- 查询变化时一次计算全部匹配行及其匹配区间（rune 下标区间），渲染时 O(区间数) 插入 SGR。
- 保持现有高亮行为：跳过 ANSI、大小写不敏感、`Search`/`SearchCurrent` 颜色、monochrome 主题不输出 SGR、多字节按 rune 计。

**Non-Goals:**

- 不改查询匹配规则与搜索键位。
- 不改 `searchHits` 的对外语义（仍是命中行的 code 行索引列表）。

## Decisions

- 在 `searchState` 增加 `searchSpans map[int][][2]int`（codeIdx → 匹配区间的 rune 下标）或按行存放的 `[]searchSpan`，和 `searchLower string`；`refreshSearch` 对每行用 `strings.ToLower` 计算小写并寻找全部不重叠匹配（与当前 `highlightLine` 的“找到后从 found+len 继续”一致，用 rune 下标），命中则加入 `searchHits` 并把区间存入 spans。
- `highlightLine` 改为 `highlightLineWithSpans(line, spans, isCurrent)`：按 span 在可见 rune 上切换背景色；`inMatch` 的 bool 数组可由区间推导，或保留按 span 边界开关，避免为每行分配 `[]bool`。
- 清空时机：`refreshSearch` 在 q=="" 时清空 `searchSpans`/`searchLower`；`applyDiffLoaded` 调 `refreshSearch(true)` 已覆盖；其他直接清 `searchQuery` 的位置（`back.go`、`textinput.go`、`diffReload`、`openDiff`）同步清 `searchSpans`。
- 备选：在 `rebuildDiffDisplay` 缓存高亮后的行 → 与光标/主题变化耦合，放弃。

## Risks / Trade-offs

- [区间 rune 下标与 ANSI 行位置映射] → 沿用 highlightLine 现有的 `vis` 计数与 `inEsc` 逻辑，只把 bool 查询换成区间查询，单测覆盖多字节与 ANSI 行。
- [缓存不同步] → 所有修改 `searchQuery`/`diffPlain` 的入口统一走 `refreshSearch` 或清空 helper。

## Open Questions

（无）
