# Proposal: 宽度测量对纯 ASCII 走字节快速路径

## Why

`widthOf`（`internal/ui/style.go`）是 `BenchmarkTreeView` 的第一热点（约 17% flat CPU、18.5% 累计）：它对每个片段用 `for _, r := range s` 解码 UTF-8 rune 并逐字符判定（转义状态机 + `isZeroWidth`/`isWide`）。但绝大多数热路径片段（状态词 "✓"、"low"、"+57 -11"、图标、树轨、文件名）以及 `lineBuilder` 追加的着色文本都是纯 ASCII 或仅含 SGR 转义；纯 ASCII 串没有任何宽字符/组合字符，可以直接按字节计数可见字符（跳过 `\033[...m` 转义块），无需 UTF-8 解码和 rune 宽度表查询。

成熟终端库（lipgloss/termenv 对 ASCII 文本用 byte length；Go 标准库的 `strings` fast path）都对纯 ASCII 做字节级短路。

## What Changes

- `widthOf` 增加纯 ASCII 快速路径（`widthOfASCII`）：扫描字节，全部字节 `< 0x80` 时按字节状态机跳过 `\033[...` CSI 转义并累加可见列数；`< 0x20` 的非 ESC 控制字节按旧语义计 0 列，`0x7f` 与任何 `>= 0x80` 字节回退原 rune 循环。SGR 转义块仍被跳过。
- 结果必须与旧实现逐输入一致（含 SGR、表格符号、CJK、PUA 图标、组合字符、emoji）。纯 ASCII 路径不处理 PUA 图标（`0xE000..` 在字符串里是 `>=0x80` 字节，自动回退）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 显示宽度测量对纯 ASCII 文本走字节级快速路径，结果与 rune 扫描一致。
