# Spec Delta

## ADDED Requirements

### Requirement: 帮助页键列宽预计算复用

帮助页键列宽 SHALL 基于静态键表预计算一次并在后续调用中复用，MUST NOT 在每次渲染 key 行或计算描述宽度时重复扫描整个键表；结果 MUST 与逐次扫描计算一致。

#### Scenario: 帮助页重复渲染
- **WHEN** 帮助页在同一键表上渲染多行（多个 key 行、描述宽度、长帮助）
- **THEN** 键列宽取预计算值，各行对齐与旧实现一致

#### Scenario: 下限与过滤规则保持
- **WHEN** 键表中最长键不足 `helpKeyCol` 或无合法条目
- **THEN** 返回 `helpKeyCol` 下限，不影响无 HELP 段条目的过滤
