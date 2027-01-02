# Spec Delta

## ADDED Requirements

### Requirement: TUI 帮助 overlay 紧凑分区与分区跳转
TUI 的 `?` 帮助 overlay SHALL 以紧凑着色标签显示各分区标题（不再用满宽横线），空查询时在正文顶部显示分区指南行；`tab` / `shift+tab` SHALL 在分区之间循环跳转并把目标分区滚入视口；`/ ` 搜索、`Esc` 清理与关闭、底部提示 SHALL 保持现有行为并补充 `tab sections` 提示。

#### Scenario: 打开帮助显示分区标签与指南
- **WHEN** 用户在任意页面按 `?`
- **THEN** 帮助正文由紧凑着色分区标题（如 `▸ tree`）分隔，空查询时顶部有一行分区指南，底部提示含 `/ search`、`tab sections`、`esc close`

#### Scenario: 分区跳转
- **WHEN** 用户在帮助页按 `tab`
- **THEN** 滚动位置跳到下一个分区标题处；再按 `shift+tab` 回到上一个分区

### Requirement: help keys 与 --help 输出稳定
TUI 帮助 overlay 的改版 MUST NOT 改变 `diffwalk help keys` / `KeymapUsageTextAt` 的文本格式与内容（`--help` 键表与 README 键表继续同步）；新增帮助专用键 `help-sections` MUST 不进入 `--help` 键表（`Usage: false`）。

#### Scenario: help keys 不变
- **WHEN** 运行 `diffwalk help keys`
- **THEN** 输出仍为 `keys:` 开头的纯文本键表，不含 `tab sections` 行
