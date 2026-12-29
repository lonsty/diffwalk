# Proposal: widthOf 单遍字节驱动扫描，非 ASCII 串不再二次扫描

## Why

当前 `widthOf` 对含任何非 ASCII 字节的输入（树行里的 `✓`、PUA 图标、中文等）先从 `widthOfASCII` 字节扫一遍，遇到高字节返回 false，再从头用 `for _, r := range s` 做 rune 解码扫第二遍。pprof（`BenchmarkTreeView`）显示 `widthOf` 的 rune 循环（约 20% CPU）与 `widthOfASCII` 的失败前缀扫描叠加，而这些字符串正是树/状态区的主要输入。

成熟实现（Go 标准库 `utf8` 系列、ansi 库）用单遍扫描：ASCII 字节直接处理，只有高字节才用 `utf8.DecodeRuneInString` 解码该 rune 并按其类别累加列数。这样无需“快速路径失败→回退重扫”。

## What Changes

- `widthOf` 改为单遍字节驱动循环：文本状态下 ASCII 字节按原语义（ESC 进转义、`<0x20` 计 0、`0x7f` 与 `0x20..0x7e` 计 1）计数；`>=0x80` 字节用 `utf8.DecodeRuneInString` 解码，按原 rune 分类（PUA +1、`isZeroWidth` +0、`isWide` +2、其余 +1）计数；CSI/ESC 状态按字节处理（CSI 终止字节只在 ASCII `0x40..0x7e`，高字节不会终止）。
- `widthOfASCII` 保留为其单遍扫描的 ASCII 出口（或删除并内联），所有输入结果与旧实现逐字节一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 显示宽度测量改为单遍扫描，含非 ASCII 字符的字符串不再先扫前缀再重扫；宽度结果不变。
