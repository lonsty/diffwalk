# Design

## Context

`internal/ui/style.go` 的 `fg(c, s)` 每次调用都通过 `sgrFgOpen(c)` 解析颜色（`parseHexColor` 处理 `#rrggbb`，`isDecimalColor` 处理 256 色索引）并拼接 `"\033[38;5;Nm"` / `"\033[38;2;r;g;bm"` 前缀；`bgc`/`sgrBgOpenSeq` 同理。行构造器 `lineBuilder`（`internal/ui/style.go`）的 `add(s)` 依次 `WriteString(s)` 并 `l.w += widthOf(s)`（扫描整串，含转义序列）。

`renderRow`、`renderRepoRow`、`renderClaudeRow` 中大量 `b.add(fg(color, plainText))` 调用每帧重复解析同一批主题颜色并临时拼接完整着色字符串，再让 `widthOf` 重新扫描前缀和文本。

主题颜色只在 `themes`（dark/light）与 `monoTheme` 中定义，是固定的字符串集合；测试会切换 `m.theme` 到不同主题（`themes["light"]`、`monoTheme`）。

## Goals / Non-Goals

**Goals:**

- 前景/背景 SGR 前缀按颜色字符串缓存，主题颜色在 init 期预填充，查询不分配。
- `lineBuilder.addColored(c, s)` 直接写入缓存前缀 + 原文 + `"\033[39m"`，宽度按 `widthOf(s)` 增量累加。
- 替换 `b.add(fg(...))` 中参数为未样式化文本的调用点；输出 bytes 与 `Width()` 与旧路径完全一致。

**Non-Goals:**

- 不改 `bold`/`faint`/`bgc`/`applyBg`、不改 `widthOf`/`vw` 的语义，不做主题结构化缓存。
- 不替换 `b.add(fg(...))` 之外含拼接的复杂调用（如 `bold(fg(...))`、含已样式化字符串的拼接），保持范围最小。

## Decisions

- 缓存实现：包级只读 map `sgrFgPrefixCache` / `sgrBgPrefixCache`，在 init 期由 `themes` 和 `monoTheme` 的所有颜色字段填充（`fg` 和 `bg` 前缀分别按各自的格式）。`sgrFgOpen` / `sgrBgOpenSeq` 先查 map，未命中再按原逻辑计算（不写入共享 map，避免动态颜色无限增长与并发写）。
  - 注意 `monoTheme` 各字段为空串：空串不应产生前缀（`""` 对应的 open 为空），查询时先走原逻辑或缓存空值即可，但 `fg("", s)` 返回 `s` 不变。
- `addColored(c, s)`：`open := sgrFgOpenCached(c)`；若 `open == ""` 直接 `add(s)`；否则 `sb.WriteString(open); sb.WriteString(s); sb.WriteString("\033[39m"); l.w += widthOf(s)`。这与 `add(fg(c, s))` 的字节输出完全一致（`fg` 在 open 非空时正是 `open + s + "\033[39m"`），而 `widthOf(open + s + "\033[39m") == widthOf(s)`（`widthOf` 跳过 CSI 转义）。
- 替换范围：`tree.go` 的 `renderRow`、`repo_picker.go` 的 `renderRepoRow`、`claude_sessions.go` 的 `renderClaudeRow` 中参数是纯文本（单个字符串/拼接的非样式文本）的 `b.add(fg(c, s))`。对 `b.add(" " + fg(...))` 这类拼接，保持原样或拆成 `b.add(" ")` + `b.addColored(...)`（拆分更直接且等价），仅做明确的等价替换。
- 备选：`sync.Map` 全动态缓存——会因装箱和并发开销抵消收益，且动态颜色无上界；init 预填充只读 map 更简单。

## Risks / Trade-offs

- [字节等价] `addColored` 必须复用 `fg` 相同的 SGR 格式（`\033[38;5;Nm`、`\033[38;2;r;g;bm`、`\033[39m`）；对空色、非法色、十进制、hex 逐项测试对照 `add(fg(c, s))`。
- [宽度等价] 只对纯文本 `s` 使用 `widthOf(s)`，不改变 `widthOf` 对转义/组合字符/emoji 的行为；测试含 PUA 图标、CJK、组合字符、emoji 的行宽一致。
- [主题切换] 缓存按颜色字符串索引，不按主题名，主题切换仍得到相同前缀；测试覆盖 dark/light/mono。
