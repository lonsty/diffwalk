# Proposal: 文件树行渲染复用增量宽度

## Why

上一轮把 `renderRow` 的着色改为 `addColored` 后，`BenchmarkTreeView` 仍约 217µs / 606 allocs。热点剩余在 `renderRow` 中反复读取 `b.String()` 再交给 `vw` 测宽（`tree.go:738/742/746/749`）：每次 `vw(b.String())` 都重新扫描已写入的整串（含转义序列）来测宽，而 `lineBuilder.Width()` 已经增量维护了同样的行宽；此外行首树轨的 `fg(...)` 每行都拼一份 `"│  "` / `"├─ "`。

成熟 TUI 行构造器（btop/ncdu 等）都在追加片段时维护当前列宽，预算判断直接读当前宽度，而不是反复测量已构造的整串。

## What Changes

- `renderRow` 中所有 `vw(b.String())` 的行宽预算读取改为 `b.Width()`（两者在 `widthOf` 语义下等价：`add` 对每个片段累加 `widthOf`，`String()` 是片段的拼接）。
- `fitTokens` 调用和 zone 裁剪预算只在同一位置复用一次当前宽度变量，避免三次重复读取。
- 保持渲染输出字节与行宽完全不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 文件树行渲染使用行构造器增量维护的宽度做裁剪预算，不再每行重复扫描整串测宽；行输出保持一致。
