# Spec Delta

## ADDED Requirements

### Requirement: 评论概览排序循环增加 author

comments overview 的 `o`/`O` 排序循环 SHALL 增加 `author` 模式（排在 `replies` 之后）：按根消息作者名不区分大小写升序（空白为 `unknown`），并列按默认 path 顺序；光标保持在选中评论上，footer 显示 `o sort: author`；keymap 文案与 README keymap 同步。

#### Scenario: 概览按作者排序
- **WHEN** 概览含 ann、bob 与空白作者的评论，用户按 `o` 循环到 `author`
- **THEN** 行顺序为 ann、bob、unknown（并列路径顺序），footer 显示 `sort: author`，光标留在原评论
