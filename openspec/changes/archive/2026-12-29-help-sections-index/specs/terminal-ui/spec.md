# Spec Delta

## ADDED Requirements

### Requirement: 帮助页按 section 预索引键表

帮助页过滤渲染 SHALL 使用启动时按 section 预分组的键表索引，每次查询只遍历该 section 的条目，MUST NOT 对每个 section 重新扫描整张键表；渲染出的 section 顺序、条目顺序与过滤结果 MUST 与逐节全表扫描一致。

#### Scenario: 查询过滤使用预索引
- **WHEN** 用户在帮助页搜索输入查询并触发帮助行重新过滤
- **THEN** 各 section 的行集合、顺序与逐节全表扫描结果一致

#### Scenario: 空 section 省略与顺序不变
- **WHEN** 过滤后某 section 无匹配条目
- **THEN** 该 section 不出现；其余 section 保持既定顺序
