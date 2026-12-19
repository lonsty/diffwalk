# Spec Delta

## ADDED Requirements

### Requirement: 评论编辑器按键说明
帮助页、`--help` 与 README 中评论编辑器的按键说明 MUST 准确描述按键语义：`Enter` 保存评论，`Shift+Enter` 换行，`Ctrl+J` MUST 被说明为终端无法上报 `Shift+Enter` 时的换行回退，`Ctrl+S` MUST 被说明为与 `Enter` 等价的保存键；说明 MUST NOT 将 `Ctrl+S` 描述为 `Shift+Enter` 的回退或把终端兼容性原因归于 `Ctrl+S`。

#### Scenario: 键位说明准确
- **WHEN** 用户查看帮助页、`--help` 或 README 的评论编辑器键位说明
- **THEN** `Ctrl+J` 被说明为终端无法上报 `Shift+Enter` 时的换行回退，`Ctrl+S` 被说明为与 `Enter` 等价的保存键，不再声称 `Ctrl+S` 是 `Shift+Enter` 的回退
