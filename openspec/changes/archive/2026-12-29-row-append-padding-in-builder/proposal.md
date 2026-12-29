# Proposal: 行尾补空格在行构造器内完成

## Why

`renderRow`、`renderRepoRow`、`renderClaudeRow` 在行尾都是：

```go
line := b.String()
if pad := width - b.Width(); pad > 0 {
    line += strings.Repeat(" ", pad)
}
```

`strings.Repeat` 先分配一段空格串，`line +=` 再分配一次完整行，两次分配两次拷贝。pprof 显示 `renderRow` 尾部的 `strings.Repeat`/`memmove` 是 `BenchmarkTreeView` 的可见热点（约 5-8% CPU）。成熟行构造器（ncdu/btop 的 Go 行输出）直接把尾部填充写入 buffer 再一次性出串。

## What Changes

- `lineBuilder` 增加 `StringPadded(width int) string`：若当前宽度小于 width，先把空格写入 builder（或补到目标宽度），再返回 `String()`；否则直接返回 `String()`。
- 三个行渲染器（文件树、仓库选择器、Claude 会话）用 `StringPadded(width)` 替换 `String()` + `Repeat` + `+=`；输出字节与宽度完全一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 行构造器负责行尾补空格到目标宽度，一次分配输出整行；行内容与宽度不变。
