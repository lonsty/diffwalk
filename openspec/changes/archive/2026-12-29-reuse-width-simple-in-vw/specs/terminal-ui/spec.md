# Spec Delta

## ADDED Requirements

### Requirement: 彩色 diff 统计单 Builder 构造

行状态区的彩色 diff 统计（`statOf`）SHALL 用单个预分配 `strings.Builder` 直接写入各彩色段与 reset 序列，MUST NOT 为每段做 `fg` 字符串拼接或创建片段切片再 `strings.Join`；返回的彩色文本、plain 宽度与颜色为空时的输出 MUST 与原实现逐输入一致。

#### Scenario: 各类文件统计文本一致
- **WHEN** 文件为 nil、二进制、新增/删除/未跟踪、仅新增或仅删除、同时增删，或主题颜色为空、256 色、#rrggbb
- **THEN** `statOf` 返回的字符串与宽度与旧实现完全一致
