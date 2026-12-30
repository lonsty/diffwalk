# Proposal: diff 页代码行省略重复 clip 与选中行重复 fitWidth

## Why

`viewDiff` 每帧对每个可见代码行都执行 `clip(line, w)`（`vw` 扫描 + 可能 `ansi.Truncate`），而对选中/hover/折叠行还先 `fitWidth(line, w)`（`widthOf` 扫描 + 可能截断/补齐），随后又 `clip(line, w)` 再测一次；`delta` 渲染的 diff 行本身已按 `w` 宽输出（`renderWithDelta` 传 `--width w`），多数行宽度 ≤ w，`fitWidth` 与 `clip` 的重复扫描成为 diff 页每帧主要开销（`renderWithDelta` 已隔离 delta；CPU profile 中 `vw`/`widthOfSimple` 在 diff 页也占可观比例）。此外 `viewDiff` 每帧对 `m.diffPlain` 全量判空（非 empty 时扫到第一行即停，但空文件/无变化时扫完整个数组）。

## What Changes

- `viewDiff` 行渲染顺序调整为：先判定 selected/hovered/folded；仅当需要背景高亮时 `fitWidth(line, w)`；最后统一 `clip(line, w)` 判断——但当行已由 `fitWidth` 处理（宽度恰为 `w`）时跳过 `clip` 的 `vw` 扫描；未高亮的行直接 `clip`。
- `clip` 内部先 `vw(s)` 再 `ansi.Truncate`；对已由 `highlightLine` 改写、宽度已知不超过 `w` 的行无需再测（保持 `highlightLine` 不改变宽度：匹配背景只插入 SGR，不增加可见列，因此原始 diff 行若宽度 ≤ w 则高亮行宽度相同——但原始行可能超过 w，仍需按 `clip` 语义在超宽时截断）。
- 行高亮 `fitWidth` 后 `withHover` 输出宽度恰为 w，`clip` 可跳过（与旧 `clip` 结果等价：`vw(line)==w` 时 `clip` 返回原串）。
- `empty` 判定：`applyDiffLoaded` 时预计算“是否有可见内容”布尔（`diffHasContent`）并缓存，viewDiff 直接使用；测试直接设置 `diffLines` 无 `diffPlain` 的回退路径保留。
- 输出字节不变（`clip`/`fitWidth` 语义保持）。

## Assumptions

- 以现有 `diff_search_spans_test.go`、`diff_open_hotpath_test.go`、`editor_test.go`、`chrome_test.go` 与新增 viewDiff 对照测试逐字节验证。
