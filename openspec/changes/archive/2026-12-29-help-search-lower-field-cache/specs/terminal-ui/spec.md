# Spec Delta

## ADDED Requirements

### Requirement: 帮助搜索复用键表小写字段

帮助页搜索 SHALL 复用预计算的键表小写匹配字段进行大小写不敏感子串匹配，MUST NOT 在每次查询输入时对整张键表逐条目逐字段执行大小写转换；匹配出的条目集合、过滤后行与无匹配判定 MUST 与逐字段转小写匹配一致。

#### Scenario: 查询输入复用预计算字段
- **WHEN** 用户在帮助页搜索输入中逐字输入或删除查询
- **THEN** 匹配结果（含 Keys、Long、Short、Notes 字段命中）与逐字段转小写匹配一致

#### Scenario: 大小写与非 ASCII 字段
- **WHEN** 查询或条目字段包含大写字母或非 ASCII 字符
- **THEN** 大小写不敏感匹配行为与旧实现一致
