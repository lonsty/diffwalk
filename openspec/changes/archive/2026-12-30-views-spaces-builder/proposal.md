# Proposal: 帧与行填充空格改用共享 spaceString，去掉一次性临时切片

## Why

渲染热路径上多处用 `strings.Repeat(" ", n)` 构造填充空格：每帧 header 的左右填充、`rule()` 的重复 `─`、`fill`/`fitWidthW`/`fillClip`、`lineBuilder.padTo`/`addColoredPadded`、`footerLineMode` 的中段填充、ref picker 每帧两列空白行（`strings.Repeat(" ", leftW)` × bodyH）、`centerLines`、`editorCursorRow` 与 `comment_card` 的分隔线。`strings.Repeat` 每次都会分配并填充一个新字符串（`strings.Repeat(" ", n)` 走 `strings.repeat` 的 bytealg 批量填充，pprof 中 `MakeNoZero` 占 tree/diff 渲染全部 alloc 的 70%+ 就是这些重复填充与 builder 预分配）。

成熟 TUI（lazygit/btop 的 view builder）通常维护一个共享空格串并按需切片，零分配；规则线的重复字符同理可用一个共享长串切片（超过缓存长度再回退 Repeat）。

## What Changes

- `internal/ui/style.go` 新增包级共享 `spaceString(n int) string`：返回由一份静态 `spaces` 常量/初始化串切片的长度 n 的空格串（n <= 缓存长度返回切片，n 超出则回退 `strings.Repeat`），以及 `repeatRule(n int) string`/`repeatDash(n int) string`（`─`/`┄` 用固定长串切片，超出回退 Repeat）。
- 替换热路径上的 `strings.Repeat(" ", n)`：`layout.go`（`footerLineMode` 两处、`centerLines`、`rule()`）、`style.go`（`fill`、`fitWidthW`、`fillClip`、`lineBuilder.padTo`、`addColoredPadded`）、`picker.go` 两列空白行填充、`quickpick.go` `gap`、`comment_editor.go` `editorCursorRow`、`comment_card.go` 边框/分隔线、`keymap.go` `helpWrappedRows` 前导缩进。
- 约定：返回的字符串只读、不修改；n <= 0 返回空串（有意与 `strings.Repeat` 对负数 panic 的行为不同）。
- 测试 `internal/ui/space_string_test.go`：`spaceString`/`repeatRule`/`repeatDash` 对所有长度（0、1、2、短、等于缓存长度、超出缓存长度、负数）与 `strings.Repeat` 字节一致；bench `BenchmarkSpaceString`（0 allocs/op）对比 `BenchmarkRefSpaceString`。

## Assumptions

- 仅替换临时填充分配，输出字节完全不变（所有既有 builder/渲染对比测试保护）；不引入全局可变状态。
- `strings.Repeat` 的其他非热路径调用（cmd、store 等）不动。
