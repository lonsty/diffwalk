# Proposal: 文件树选中行高亮与行构造器容量优化

## Why

`BenchmarkTreeView` 每帧 105 allocs / ~30KB，`BenchmarkTreeMove/2000` 每步 114 allocs（含 View）。pprof `-alloc_objects` 显示主要来源：
- `renderRow` 的 `withHover -> applyBg`（选中行）：把已经由 `lineBuilder` 拼好的整行 SGR 文本再扫描一遍并重写为新的 `strings.Builder`，每帧一份新字符串；`applyBg` 的 plain fast path 也会 `open + line + reset` 拼接新串；
- `renderRow` 的 `b.prealloc(width)` 每行按 `width*2+64` 预分配（`width=120` → 304 字节），而文件树行实际内容通常 60–100 字节，`Grow` 超配浪费内存并在大列表滚动时放大 GC；
- `appendStatusTokens` 的评论计数用 `fg(color, ic+itoa(n))` 拼临时字符串（每文件最多 2 个 `itoa` + 一次拼接），可用栈缓冲直接构造一次。

成熟 TUI（lazygit 的列表行渲染、btop 的状态条）都把“高亮背景应用”与行内容构造合并成一次写入，避免对已格式化行二次扫描；我们已在 `apply_bg_fastpath_test.go`、`pick_diff` 等有字节级基准，可在保持逐字节输出的前提下做同样的合并。

## What Changes

- `internal/ui/style.go` `lineBuilder` 新增 `highlighted(bg)`/`writeText`/`finish`：选中/悬停背景在构建行时一次写入（SGR 背景参数剥离、reset 重开、`[49m` 收尾，规则与 `applyBg` 相同），`String`/`StringPadded` 都走 `finish()`；`internal/ui/tree.go` `renderRow` 把内容构建抽成 `buildRow`，高亮行进内联构建，裁宽在已高亮行上用抽出的 `trimTreeRow` 完成，不再二次 `applyBg`。
- `internal/ui/tree.go` `appendStatusTokens`：评论计数 token 改由 `appendCommentCountToken` 用栈缓冲 `[64]byte` + `strconv.AppendInt` + `sgrFgOpen` 前后缀直接写出，去掉 `fg(...)` 中间字符串；文本、宽度与 `simple` 标志由 `TestCommentCountTokenMatchesReference` 与旧拼接参考对比。
- `internal/ui/style.go` `prealloc`：实测更小估计（`width+96`）会增加行中扩容（allocs 94→129），保留 `width*2+64`（结论在 design.md）。
- 测试 `internal/ui/tree_row_render_bench_test.go`：`TestRenderRowMatchesReference`（dark/light/mono × 宽度 20/40/80/120 × 普通/选中/悬停 × 全部行 逐字节一致）、`TestCommentCountTokenMatchesReference`、`BenchmarkTreeRow` 单行基准；`BenchmarkTreeView` 105→94 allocs/op。

## Assumptions

- 只做构建层分配优化，不改变任何可见字节与布局（`TestViewDiffCodeLinesMatchReference`、`*_builder_test.go`、`TestTree*` 全部保持通过；新增参考对比测试锁定字节一致）。
- 指标以 `BenchmarkTreeView`、`BenchmarkTreeMove`、`BenchmarkTreeRow` 的 `-benchmem` 对比为准；no observable output change。
