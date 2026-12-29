# Proposal: 行渲染固定前缀与状态区写入减少临时串分配

## Why

`renderRow` 在每行热路径上仍有大量小分配与重复扫描（`BenchmarkTreeView` 分配 profile：`renderRow` 及其调用的 `fg`/`Builder` 占 ~62% 对象；CPU profile：`renderRow` 中 `appendStatusTokens`、`rightAlignWidth`、`fill(diffBar)`、`vw(name)` 等占主要份额）：

1. 每行构造分隔符 `fg(Faint, " · ")`（拼接分配）并 `vw(sep)` 重扫；
2. 目录行 `label = fg(color, label)` 再判断 `bold`、`bold(fg(dirColor, dirName))` 拼接两次；`b.addColored` 已可直写；
3. 状态 token 构造用 `fg(...)` 拼接（`appendStatusTokens` 中多处）再 `makeStatusToken` 扫描；
4. `b.add(fill(m.diffBar(f, width), barW))` 先构造整条 diffBar 串再 `fill` 再 `add` 二次测宽；可改为在 builder 内直接写入 bar 并对齐；
5. 名称宽度 `vw(name)` 在 clip 前后最多扫两次，且多数名字是 ASCII/简单字符（可用 `widthOfSimple` 快速路径）。

## What Changes

- `renderRow` 每行复用同一分隔符宽度（按 theme 缓存或固定常量推导）；`appendStatusTokens` 的 token 文本用明确样式片段构造（保持与原 `fg` 字节一致）。
- 目录行追加行标签/名称改走 `lineBuilder.addColored`/`addBoldColored`（如有必要新增内部 helper），避免 `fg`/`bold` 中间串；保持字节一致。
- `diffBar` 增加写入 builder 的路径（`addDiffBar(b, f, width, barW)`）：计算 plus/minus 后直接 `addColored`（或 `add(faint)`），并把 `padTo`/`fill` 所需宽度用已知 `barLen` 完成；保留 `diffBar` 旧函数供测试/其它调用者。
- 名称宽度用 `widthOfSimple` 快速路径（`!simple` 时 `vw`）。
- 输出字节与现有参考测试逐字节一致。

## Assumptions

- 以现有 `zone_width_test.go`/`status_token_width_test.go` 的 `renderRow` 参考对照和 `chrome_test.go` 等测试验证；`BenchmarkTreeView` 分配/耗时改善。
