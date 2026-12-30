# Spec Delta

## ADDED Requirements

### Requirement: diff 行号输入态状态栏与帮助文档
diff 页行号输入激活时，页脚左侧 MUST 显示 `line <输入>` 徽标（空输入为 `line`），页脚提示 MUST 显示 `type line number`、`⌫ delete`、`⏎ jump`、`esc cancel`；行号输入 MUST 作为文本输入模态优先于 diff 搜索与页面快捷键。帮助页、`--help` 与 README 键位块 MUST 经单一来源表包含 `:` 行号跳转条目，README Limitations MUST 不再声称不能按行号跳转（仅保留不支持符号跳转）。

#### Scenario: 行号输入页脚
- **WHEN** diff 页按 `:` 键入 `12`
- **THEN** 页脚徽标显示 `line 12`，提示含 `jump` 与 `cancel`

#### Scenario: 文档同步
- **WHEN** 运行键位文档一致性测试并查看 README
- **THEN** 帮助页、`--help` 与 README 均列出 `:` 行号跳转，Limitations 说明不跳转符号
