# Proposal: 宽度扫描同时报告是否需要 vw 重扫，去掉 lineBuilder 二次扫描

## Why

`lineBuilder.add`/`addColored` 现在做两遍扫描：先 `widthOf(s)` 测宽，再 `trackWidth(s)` 用 `range` 逐 rune 判断是否存在 `unsafeWidthRune`（需要 `displayWidth` 回退 `vw` 重扫的 grapheme 序列）。pprof（`BenchmarkTreeView`）显示 `trackWidth` 约占 4-6% CPU，是 `renderRow` 内的第二遍 rune 循环。而 `widthOf` 本身已逐 rune/逐字节扫描过同样的文本，顺路即可报告是否所有 rune 都属于 simple 集合。

成熟实现会把“宽度 + 特殊性”在一次扫描中返回，避免同一字符串遍历两次。

## What Changes

- `widthOf` 增加一个同时返回 `simple bool` 的内部变体（例如 `widthOfSimple(s string) (width int, simple bool)`）：扫描过程中若遇到非 simple rune（控制字节、0x7f、非 ASCII 且不在 simple 白名单）则 `simple=false`；语义与旧 `widthOf(s)` + `unsafeWidthRune` 遍历等价。
- `lineBuilder.add`/`addColored` 用一次调用同时得到宽度与 simple 标志，删除 `trackWidth` 的二次 rune 循环；`displayWidth`、`vw`、`needsVW` 语义不变。
- 结果：任意输入下 `lineBuilder` 的 `Width()`/`displayWidth()`/`String()` 与旧实现一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 行构造器在同一次宽度扫描中获得 grapheme 特殊性标志，不再对每段做第二遍 rune 扫描；输出与宽度不变。
