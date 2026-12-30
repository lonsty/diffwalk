# Proposal: 帮助页行渲染（helpRow）改单 Builder 并复用键列宽度

## Why

帮助页 `helpRow` 每行做 `fill(k, helpKeyWidth())`（每个 key 串都 `vw` 扫描 + `strings.Repeat` + `fg` 拼接）再 `"   " + fg(Accent, filled) + fg(Body, d)` 多层拼接；打开帮助（`?`）时一次生成全部约 100+ 行，渲染帮助每帧还会经 `scaffoldLines` 扫描。键列宽度 `helpKeyWidth()` 已在包初始化时缓存，但每行仍分别重扫 key 串自身宽度再补齐，且 `fill` 对已染色串使用 `vw`。改为单预分配 `lineBuilder`：写 3 空格缩进、Accent 前缀 + key 文本 + 补齐空格 + 重置、Body 前缀 + 描述 + 重置；key 宽度用 `widthOfSimple`/字节快速路径（key 文案均为 ASCII/简单字符）。输出逐字节一致。

## What Changes

- `helpRow(k, d)` 使用单 `lineBuilder`：`"   "`、`addColored(Accent, k)`、按 `helpKeyWidth()` 补齐的空格、`addColored(Body, d)`；输出与旧实现逐字节一致（含 mono/自定义主题与宽 key 字符）。
- 同文件 `rowForKey`? 仅 `helpRow` 被 helpWrappedRows / repoStatusLegend 使用；`repoStatusLegendFor` 走同一路径受益。
- 新增参考测试：`TestHelpRowMatchesReference` 覆盖主题（dark/light/mono/自定义）、key 宽度（短、正好列宽、超宽 key）、空 key、空描述、中文/emoji 描述、各类 keymap 文案；并新增 `BenchmarkHelpRow`/`BenchmarkRefHelpRow`、`BenchmarkHelpLines`（若可构造）。

## Assumptions

- 只替换拼装，输出与布局不变；现有 `help_*_test.go`、`help_alignment`、`help_sections_index` 等测试验证。
