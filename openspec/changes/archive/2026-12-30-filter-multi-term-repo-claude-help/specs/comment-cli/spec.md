# Spec Delta

## ADDED Requirements

### Requirement: comment sessions --match 多词 AND

`diffwalk comment sessions --match QUERY` SHALL 将 QUERY 按空白切分为多个不区分大小写的词并全部匹配（每个词命中会话工作目录含 `~` 形式、显示名或会话 ID 之一）；空或仅空白查询 MUST 等价于不过滤；与 TUI Claude 会话选择页使用同一匹配规则。

#### Scenario: 多词匹配会话
- **WHEN** 会话 `alpha` 目录 `/work/repo`，运行 `diffwalk comment sessions --match "alpha work"`
- **THEN** 该会话保留；运行 `--match "alpha nowhere"` 时无会话输出
