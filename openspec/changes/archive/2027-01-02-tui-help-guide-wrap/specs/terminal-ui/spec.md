# Spec Delta

## MODIFIED Requirements

### Requirement: TUI 帮助 overlay 紧凑分区与分区跳转
TUI 的 `?` 帮助 overlay SHALL 以紧凑着色标签显示各分区标题（不再用满宽横线），空查询时在正文顶部显示 `sections:` 分区指南；指南行 SHALL 按终端宽度换行（保留 `sections: ` 前缀、续行缩进对齐）且 MUST 不丢弃任何分区名（navigation、tree、repo、refs、diff、editor、comments、claude、help、mouse、status），`sections: ` 用 Dim 色、分区名用 Body 色；`tab` / `shift+tab` SHALL 在分区之间循环跳转并把目标分区滚入视口；`/` 搜索、`Esc` 清理与关闭、底部提示 SHALL 保持现有行为并补充 `tab sections` 提示。

#### Scenario: 打开帮助显示分区标签与指南
- **WHEN** 用户在任意页面按 `?`
- **THEN** 帮助正文由紧凑着色分区标题（如 `▸ tree`）分隔，空查询时顶部以 `sections: ` 开头的指南（可能换行）列出全部 11 个分区名，底部提示含 `/ search`、`tab sections`、`esc close`

#### Scenario: 指南行窄宽度换行不丢项
- **WHEN** 终端宽度为 20、40、80 或 100
- **THEN** 指南行按宽度换行，所有分区名均出现，每行显示宽度不超过终端宽度；`sections: ` 为 Dim、分区名为 Body，mono 主题无颜色 SGR

#### Scenario: 分区跳转
- **WHEN** 用户在帮助页按 `tab`
- **THEN** 滚动位置跳到下一个分区标题处；再按 `shift+tab` 回到上一个分区
