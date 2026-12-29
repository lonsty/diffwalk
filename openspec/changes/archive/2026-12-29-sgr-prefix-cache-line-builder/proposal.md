# Proposal: 缓存颜色 SGR 前缀并让行构造器直接着色

## Why

`BenchmarkTreeView`（2000 文件合成模型，120×40）每帧约 245µs / 877 allocs。pprof 显示热点集中在样式拼接：`fg()` 每次调用都重新解析颜色字符串（`parseHexColor` / `isDecimalColor`）并拼接 `"\033[38;...m"` 前缀，`renderRow` 中约 10 处 `b.add(fg(...))` 每行都走一遍；`lineBuilder.add` 又用 `widthOf(s)` 重新扫描带转义序列的整串来累加行宽。`renderRow` 占 49% 累计 CPU，`sgrFgOpen` 约 8% 累计 CPU、约占 11% 分配。

成熟 TUI 库（lipgloss / termenv、btop/ncdu 风格的 Go 行构造器）都把样式 SGR 前缀按颜色缓存，并在行构造时用已知文本宽度增量维护行宽，而不是反复解析/扫描。

## What Changes

- 为前景/背景 SGR 序列的前缀（`sgrFgOpen` / `sgrBgOpenSeq`）增加只读缓存：主题颜色是固定字符串集合，init 期从内置主题（dark/light/mono）预填充，运行时未命中的任意颜色按值计算（有界缓存，避免动态颜色无限增长）。
- `lineBuilder` 增加 `addColored(c, s)`：直接写入缓存的前景前缀 + 原文 + `"\033[39m"`，行宽按 `widthOf(s)` 增量累加，不再生成 `fg(c, s)` 临时字符串，也不再扫描转义序列测宽。
- 将 `renderRow`（`internal/ui/tree.go`）、`renderRepoRow`（`internal/ui/repo_picker.go`）、`renderClaudeRow`（`internal/ui/claude_sessions.go`）中参数为未样式化文本的 `b.add(fg(...))` 改为 `b.addColored(...)`；输出字节与宽度必须与旧路径完全一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 行构造器直接使用缓存的前景 SGR 前缀着色并增量维护宽度，渲染输出与逐次拼接 `fg()` 完全一致。
