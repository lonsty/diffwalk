# Design

## 内联高亮

`lineBuilder.highlighted(bg)` 已存在：记录背景并在 `String`/`StringPadded` 结尾补 `\033[49m`，写入路径按 `applyBg` 规则剥离 SGR 背景参数、reset 后重开背景。`renderRepoRow` 与 `renderClaudeRow` 改为：

```go
bg := highlightBg(m.theme, selected, hovered)
var b lineBuilder
b.prealloc(width)
if bg != "" {
    b.highlighted(bg)
}
// ... 原 add/addColored/... 写入保持不变 ...
return b.StringPadded(width)
```

当 `bg == ""`（mono 主题或无选中/悬停）时与旧 `withHover` 等价（直接返回原行）。与 `renderRow` 不同，这两页的行在写入后不再做 `trimTreeRow` 式的二次裁剪（仅 `rightAlignWidth` 与 `StringPadded` 填充），所以不需要回退路径。

共享小 helper `highlightBg(th Theme, selected, hovered bool) string` 放到 `render.go`，由 `renderRow`、`renderRepoRow`、`renderClaudeRow` 共用（`sgrBgOpen` 不可表示时返回 ""）。

## 目录计数

`renderRepoRow` 目录计数原来是 `fg(m.theme.Guide, cnt)`：改为 `style.go` 的 `coloredSmall(c, s)`（`[32]byte` 栈缓冲：`sgrFgOpen(c) + s + "\033[39m"`，无色 theme 或超长时直接返回 `s`），字节与 `fg` 相同，由 `TestColoredSmallMatchesFg` 校验。

## 测试

`picker_inline_highlight_test.go`：参考输出通过把模型主题的 `SelBg`/`HoverBg` 清空的 plain 副本渲染得到无高亮行，再经 `withHover` 包一层（即旧两遍路径），与内联高亮输出逐字节对比；覆盖 dark/light/mono、selected/hovered/plain、宽度 30/60/100/140，以及目录节点、干净/脏仓库、状态错误仓库、带 ESC 名称后备分支、无名会话与不可发送会话、icons 开关。`TestColoredSmallMatchesFg` 覆盖主题色/无效色/多长度字符串。基准 `BenchmarkRenderRepoRowSelected`（16 allocs/op，含状态段与 hover 序列）与 `BenchmarkRenderClaudeRowSelected`（1 alloc/op）。
