# Spec Delta

## ADDED Requirements

### Requirement: 忽略规则匹配预编译常见模式

低关注忽略规则匹配 SHALL 在解析时为字面量及仅含 `*` 前缀/后缀/包裹的简单模式预编译匹配方式，匹配路径段时 MUST NOT 对这些模式调用通用 glob 解析；匹配结果 MUST 与通用 glob（`path.Match`）一致，其余含 `?`、`[`、`]`、`\` 或 `**` 的模式 MUST 保持原有匹配语义。

#### Scenario: 字面量与前后缀通配快速匹配
- **WHEN** 规则包含 `*.sum`、`*_test.go`、`go.sum` 等简单模式并匹配路径
- **THEN** 匹配结果与 `path.Match` 一致，且不逐次执行 glob 解析

#### Scenario: 复杂模式保持原语义
- **WHEN** 规则包含 `?`、字符类 `[...]`、转义或 `**` 跨目录通配
- **THEN** 匹配结果与原实现一致
