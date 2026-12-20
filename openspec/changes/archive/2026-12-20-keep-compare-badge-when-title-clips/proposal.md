# Proposal

## Why

窄终端下 header 标题被整体从右侧截断，标题尾部的比较模式徽标 `[2-dot]` / `[3-dot]` 最先丢失；`diff` 页又是 `c` 切换比较模式的入口，用户在最需要确认当前模式时看不到它。参考常见 TUI 做法，标题的固定状态徽标应优先保留，次级统计文本先裁剪。

## What Changes

- header 标题裁剪时按段处理：优先保留页面上下文与尾部的模式徽标，统计/详情段在放不下时整段省略（保留前导 `…` 或直接截断详情），模式徽标不因窄宽度消失。
- 单段标题（如 diff 文件路径）放不下时仍按列截断。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: Header 信息层次与 ref chips / 统一页面框架补充窄宽度标题裁剪优先级。

## Impact

- `internal/ui/layout.go`、`internal/ui/quickpick.go`: 标题渲染带宽度预算并保留徽标段。
- 测试：窄宽度标题保留模式徽标与页面上下文。
