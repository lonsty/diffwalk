# Design

## Context

`helpSections` 是固定顺序的 section 名列表；`keymap` 是全局静态 `[]keyEntry`。`helpKeymapLinesFor` 当前：`for _, sec := range helpSections { for _, e := range keymap { if e.HelpSec != sec { continue } ... } }`。已用 `keymapSearchLower`（按 keymap 下标）做小写字段匹配。

## Goals / Non-Goals

**Goals:**

- 帮助过滤只遍历目标 section 的条目（O(entries) 而非 O(sections×entries)）。
- 顺序/结果完全一致。

**Non-Goals:**

- 不改搜索匹配规则、帮助页布局、helpCache。

## Decisions

- 包级预计算：`var keymapSectionIdx = func() map[string][]int { ... }()`，遍历 keymap 一次，按 `e.HelpSec` 收集原始下标（保留原表顺序）。
- `helpKeymapLinesFor`：`for _, sec := range helpSections { for _, i := range keymapSectionIdx[sec] { e := keymap[i]; if q != "" && !helpEntryMatchesLowered(i, ql) { continue } ... } }`。
- 未列在 helpSections 的 section 仍不渲染（与原逻辑一致）。

## Risks / Trade-offs

- [索引与 keymap 漂移] → 同一包级初始化从 keymap 派生；测试校验索引覆盖与顺序一致。
