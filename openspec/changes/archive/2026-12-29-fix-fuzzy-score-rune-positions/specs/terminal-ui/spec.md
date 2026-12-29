# Spec Delta

## ADDED Requirements

### Requirement: ref picker 分支模糊过滤按 rune 匹配

ref picker 的分支列过滤 MUST 按 rune（而非 byte 偏移）进行有序子序列模糊匹配与计分：查询中的每个 rune MUST 按顺序出现在分支名中，MUST NOT 因多字节字符被字节截断而漏匹配；排序代价 MUST 基于 rune 位置，使连续、靠前的匹配优先。ASCII 分支名的既有匹配与排序行为 MUST 保持不变。

#### Scenario: 非 ASCII 分支名匹配
- **WHEN** 用户输入中文或重音字符作为分支过滤查询
- **THEN** 包含该字符序列（按 rune 顺序）的分支被匹配，不出现 byte 下标截断导致的漏匹配

#### Scenario: 非 ASCII 匹配排序
- **WHEN** 多个分支同时匹配同一个含非 ASCII 字符的查询
- **THEN** 连续、靠前匹配的分支排在分散、靠后匹配的分支之前
