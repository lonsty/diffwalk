# Design

## Context

`internal/ui/keymap.go` 定义 `helpKeyCol = 15` 与 `helpRow` 的 `fill(k, helpKeyCol)`；`KeymapUsageText` 使用 `fill(e.Keys, 14) + " "`。`shift+↓ shift+↑` 的显示宽度超过 15，`fill` 不再补空格，描述紧跟其后。

## Goals / Non-Goals

**Goals:**
- 键位列宽自适应最宽键位，始终保留至少一个空格间隔。

**Non-Goals:**
- 不改动键位字符串、键位分配或帮助页布局其他部分。

## Decisions

- 在 `internal/ui` 增加 `helpKeyWidth()`：遍历 `keymap` 中带 `HelpSec` 的条目，取 `vw(e.Keys)` 最大值，与现有 `helpKeyCol`（15）取较大者（或直接 = max(15, maxWidth)）；`helpRow` 使用该宽度。
- `KeymapUsageText` 使用同一宽度（`helpKeyWidth()`，不再硬编码 14）并保留 `+ " "` 分隔。
- 保持 `helpKeyCol` 常量作为下限（供测试 `wantCol := 3 + helpKeyCol` 兼容，改为调用 `helpKeyWidth()`）。

## Risks / Trade-offs

- [测试引用固定 15 列] → 更新 `help_search_test.go` 使用 `helpKeyWidth()`。
