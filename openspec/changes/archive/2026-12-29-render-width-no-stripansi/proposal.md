# Proposal: 渲染宽度计算复用 vw 不再预先 stripANSI

## Why

多处渲染代码写成 `vw(stripANSI(label))`（`comment_card.go` 的 `commentBoxTop`/`dashedBoxTop`、`layout.go` 的 `renderHeaderWithTitle` 分支）。`vw` 本身已经单遍跳过 SGR/CSI 转义并正确处理可见宽度；先 `stripANSI` 再 `vw` 会对同一字符串做两次遍历并分配一份中间字符串。成熟 TUI 库直接使用带转义感知的宽度函数（如 lipgloss `Width`），不重复剥离。

## What Changes

- 将 `vw(stripANSI(x))` 替换为直接 `vw(x)`，保持宽度结果一致（`vw` 对 ANSI 与可见 rune 的规格与 stripANSI 后再测宽等价）。
- 其余类似 `vw(stripANSI(...))` / 重复测宽点同样清理。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 渲染路径宽度测量不再预剥离 ANSI，消除重复遍历与临时分配，布局宽度不变。
