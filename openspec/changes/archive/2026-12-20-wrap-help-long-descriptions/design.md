# Design

## Context

帮助页的每一行由 `keymap.go` 的 `helpKeymapLinesFor` 用 `m.helpRow(keys, desc)` 渲染成一条字符串，`help.go` 的 `helpLines`、`helpTotalLines`、`viewHelp` 与滚动逻辑都把这个 `[]string` 当显示行。`--help` 的 `KeymapUsageText` 和 README 的 `readmeKeymapMarkdown` 复用同一张表，但是非交互输出。说明列宽度由 `helpKeyWidth()` 计算（最宽键位 + 1 空格，下限 15）。

## Goals / Non-Goals

- 目标：帮助页长说明与备注在终端内按词软换行、续行与说明列对齐；行数统计与滚动按实际显示行。
- 非目标：不改变 `--help`/README 输出；不改变帮助搜索匹配规则；不改变其他页面的折行行为。

## Decisions

- 在 `helpKeymapLinesFor` 中加入宽度感知：先计算说明列起始列 `3 + helpKeyWidth()`，可用宽度为 `m.width - (3 + helpKeyWidth())`（下限 1）。用既有 `wrapCommentLines`（词边界优先、硬断长词、保留显式换行）对 `Long` 和 `Notes` 文本折行；首行带键列，续行用 `helpRow("", cont)` 让说明从同一列开始。
- 分区标题、搜索过滤逻辑不变，过滤仍用原始 `e.Long`/`e.Notes` 字段。
- `--help` 与 README 的生成函数不改动，继续输出完整单行。

## Risks / Trade-offs

- 宽终端（>= 约 160 列）下所有说明一行放下，行数不变，现有测试与滚动行为保持一致。
- 极窄宽度（< 说明列）时可用宽度限制到 1，`wrapCommentLines` 本身下限为 4；说明列再按 `max(1, ...)` 处理即可，不会越界。
