# Proposal: ASCII 宽度快速路径按 8 字节块扫描

## Why

`widthOfASCII` 目前逐字节循环，每个字节做边界与状态判断；pprof 中 `widthOf` 仍是 `BenchmarkTreeView` 的最高 flat 热点（约 18%），而 `lineBuilder.trackWidth` 又对同一文本做第二遍 rune 循环。成熟字符串库（Go `strings`/`bytes` 的 ASCII 快速路径）会用 8 字节 word 一次判断整块是否为普通可打印 ASCII（无 ESC/控制/高位字节），只有块内有特殊字节才走逐字节状态机。常见片段（文件名、路径、状态词、数字）都是整块可打印 ASCII。

## What Changes

- `widthOfASCII` 增加 8 字节 chunk 快速跳过：当 8 字节都在 `0x20..0x7e` 且不在转义状态时，直接 `n += 8` 并前进 8；否则退回原逐字节状态机处理该块。
- 结果逐输入与旧实现一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: ASCII 显示宽度测量按块跳过普通可打印字节加速，结果不变。
