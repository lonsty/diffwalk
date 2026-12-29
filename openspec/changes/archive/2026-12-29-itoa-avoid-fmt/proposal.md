# Proposal: itoa 用 strconv.Itoa 避免 fmt.Sprint 反射开销

## Why

pprof 显示 `renderRow` 的 `fileStatusZone` 与目录计数及多个渲染/状态文本路径调用 `itoa`，而 `itoa` 当前是 `fmt.Sprint(n)`（`internal/ui/render.go:48`）。`fmt.Sprint` 每次调用经过接口装箱、反射式格式化与临时 buffer 分配；`BenchmarkTreeView` 里 `fmt.(*fmt).fmtInteger`、`fmt.Sprint` 已出现在 CPU 热区。成熟 Go 代码普遍用 `strconv.Itoa` 做整数转字符串，零反射且可内联。

## What Changes

- `itoa` 改为 `strconv.Itoa`。
- 行为不变（相同的十进制字符串）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 行渲染与状态文本的整数格式化走零反射的快速路径，输出不变。
