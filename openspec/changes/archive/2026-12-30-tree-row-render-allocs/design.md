# Design

## 单遍行高亮（lineBuilder 内联背景）

`internal/ui/style.go` 的 `lineBuilder` 增加 `highlighted(bg)` / `writeText(s)` / `finish()`：

- `highlighted(bg)` 必须在写入任何内容前调用：写入 `sgrBgOpen(bg)` 并记录 `bg`；`bg` 为空或不可表示（mono 主题）时不启用，因此 mono 无背景且无额外扫描。
- 当 `bg != ""` 时，`add`/`addColored`/`addColoredKnown`/`addColoredPadded` 把文本写入 `writeText`，其遍历规则与 `applyBg` 相同：SGR `m` 参数经 `stripBgParams` 去掉背景参数，reset/空 SGR 后重写背景开始序列，CSI `K` 丢弃，其他字节原样拷贝。`addColored` 的前缀不含背景参数、结尾 `\033[39m` 为前景重置（不清背景），所以无需额外重开。
- `finish()` 在 `bg != ""` 时追加 `\033[49m`；`String()` 与 `StringPadded()` 都走 `finish()`，避免任何未闭合背景泄漏到后续行。
- `renderRow` 把内容构造抽成 `buildRow(b, r, width)`；选中/悬停且背景可表示时先 `b.highlighted(bg)` 再 `buildRow`、`StringPadded`，整行只构建一次、无 `applyBg` 二次扫描。裁宽（窄终端/超长路径/嵌入换行）直接在已高亮行上调用抽出的 `trimTreeRow(line, b, width)`，与旧的“先裁 plain 再 withHover”在现有参考测试中逐字节一致（含 dark/light/mono、宽度 20/40/80/120、全部行）。
- `prealloc(width)` 估计：实测改为 `width+96` 会在行中触发 `Grow`（94→129 allocs），因此保留 `width*2+64`。

## 评论计数状态 token

`appendCommentCountToken(dst, m, counts)` 用 `[64]byte` 栈缓冲 + `strconv.AppendInt` + `sgrFgOpen` 前缀直接按旧 `fg(...)` 拼接顺序写出（颜色：`resolved == total` 时 CommentFold，否则 CommentMeta；outdated 追加 ` !N` 用 Modified），移除 `appendStatusTokens` 中不再使用的 `add` 闭包。宽度用 `widthOfSimple(icon)` 加数字位数；`simple` 标志沿用 `widthOfSimple` 的判断（Nerd Font 图标因 `text='!'` 在 `widthOfSimple` 中非 simple，与旧 `makeStatusToken` 行为一致，由 `TestCommentCountTokenMatchesReference` 锁定文本、宽度与 `simple` 标志）。

## 结果与测试

- `internal/ui/tree_row_render_bench_test.go`：`refRenderRow`（旧两遍包裹：buildRow → trim → withHover）对比 `renderRow` 逐字节；`refCommentCountToken`（旧 `fg()` 拼接）对比新 token 文本/宽度/flags（icons on/off、三种主题、含 outdated 组合）；`BenchmarkTreeRow` 单行 3 allocs/op。
- `BenchmarkTreeView` 105→94 allocs/op（~29.7KB→29.3KB），`BenchmarkTreeMove/2000` 114→102 allocs/op。
