# Proposal: 页面框架直接接收行切片，避免 Join 后再 Split

## Why

所有页面视图（文件树、diff、帮助、选择器、仓库选择器、Claude 会话）构造完 body 行切片后调用 `m.scaffold(strings.Join(lines, "\n"))`，而 `scaffold` 第一件事是 `strings.Split(body, "\n")` 还原行切片。pprof 显示 `scaffold` 占 `BenchmarkTreeView` 分配约 33%（其中 `strings.Join` 约 18MB/2000 次，`strings.Split` 1.2MB）；此外 `scaffold` 对每行做 `trimWidth`，多数行本身已由行构造器限宽。

成熟 TUI 框架（bubbletea/lipgloss view 函数直接输出行列表再拼接）不会在视图边界往返 Join/Split。改成 `scaffoldLines(lines []string)` 直接接收行切片，`strings.Join` 只在最终拼装一帧时做一次（且可预分配总长度）。

## What Changes

- `scaffold` 保持原签名供测试/现有调用兼容（内部反转为 `scaffoldLines(strings.Split(body, "\n"))`），新增 `scaffoldLines(lines []string) string` 直接接收行切片；所有页面视图改为传行切片，去掉各自的 `strings.Join(..., "\n")`。
- `scaffoldLines` 仍执行原逻辑：行数补齐/裁剪到 `bodyHeight()`、逐行 `trimWidth`、页眉/页脚装配。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 页面视图把行切片直接交给框架装配，避免每帧一次 Join+Split 往返；输出与旧实现一致。
