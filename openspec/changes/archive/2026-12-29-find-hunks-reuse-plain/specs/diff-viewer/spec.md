# Spec Delta

## ADDED Requirements

### Requirement: hunk 索引复用纯文本行

差异加载 SHALL 复用已剥除 ANSI 的纯文本行定位 hunk 标题（可见文本以 `@@ ` 开头或等于 `@@`），MUST NOT 为 hunk 定位对原始行重复剥 ANSI；定位结果 MUST 与逐行剥 ANSI 判定一致。

#### Scenario: 带 ANSI 的 hunk 标题
- **WHEN** 差异渲染行中 hunk 标题带有颜色转义序列
- **THEN** hunk 索引包含该行，与逐行剥 ANSI 后判定结果一致

#### Scenario: 非标题行不误判
- **WHEN** 行内代码包含 `@@` 但不位于行首（或无 `@@ ` 前缀）
- **THEN** 该行不进入 hunk 索引
