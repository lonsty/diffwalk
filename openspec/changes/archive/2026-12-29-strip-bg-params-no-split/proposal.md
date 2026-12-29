# Proposal: stripBgParams 单遍扫描参数字符串，避免逐参数 Split 分配

## Why

hover/选中行高亮通过 `applyBg` 重写行内每条 SGR 序列，逐条调用 `stripBgParams(params)`（`internal/ui/render.go`）。当前实现对参数串 `strings.Split(params, ";")` 分配切片与子串，并对每个参数的 `:` 再做 `strings.SplitN(fields[i+1], ":", 2)` 分配。分配 profile（`BenchmarkTreeView`，选中首行）显示 `strings.Split`/`genSplit` 与 `stripBgParams` 是可观分配来源，pprof CPU 也在 `applyBg`/`stripBgParams`。

成熟 ANSI 解析器（muesli/termenv、charmbracelet/x/ansi）对 CSI 参数直接按 `;`/`:` 边界扫描，不拆分成字段数组。

## What Changes

- `stripBgParams` 改为单遍扫描 `params`：按 `;` 逐段取参数子串（切片，不分配）。保留原语义：空字段/0 → reset 且保留 `"0"`；48 → 丢弃 48;2;r;g;b（5 值）或 48;5;n（3 值）或 48;next；49 → 丢弃；38/58 扩展色按原逻辑保留其参数（用 `:` 前缀判断 2/5）；其它参数保留。返回值（保留参数字符串、是否含 reset）逐输入与旧实现一致。
- 新增对照测试：对旧实现（保留 Split 版参考实现）随机/边界参数串断言结果一致，并加 benchmark。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 行高亮的 SGR 背景参数剥离按单遍扫描实现，不再为每个参数拆分字段切片；高亮输出与旧实现一致。
