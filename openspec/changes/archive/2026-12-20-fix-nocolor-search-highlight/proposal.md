# Proposal

## Why

`NO_COLOR` 单色模式下 diff 搜索高亮在 `highlightLine` 中直接拼接 `\033[48;5;<color>m`，而单色主题的 `Search`/`SearchCurrent` 为空串，实际输出了残缺的 `\033[48;5;m` 转义序列。这违反单色模式“不输出颜色转义”的规范，终端可能把它误解析成其他颜色或残留状态。

## What Changes

- diff 搜索高亮改用既有的 `sgrBgOpen`/颜色序列助手；颜色为空时不输出任何转义序列。
- 单色模式下搜索仍定位匹配并更新光标/尾部计数，只是不绘制背景色。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `adaptive-theme`: NO_COLOR 单色模式要求补充搜索高亮不输出空的背景转义。

## Impact

- `internal/ui/diff.go`: `highlightLine` 仅在有有效背景色时输出背景 SGR。
- 测试：`NO_COLOR` 搜索高亮输出检查。
