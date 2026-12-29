# Spec Delta

## ADDED Requirements

### Requirement: 整数转字符串走零反射快速路径

界面渲染中的整数转字符串 SHALL 使用 `strconv.Itoa`，MUST NOT 经 `fmt.Sprint` 反射格式化；对任意 int 值输出 MUST 与旧实现一致。

#### Scenario: 整数格式化输出一致
- **WHEN** 渲染目录计数、文件 diff 统计、comment 计数或状态摘要中的整数
- **THEN** 输出字符串与 `fmt.Sprint` 完全一致，含 0、负数与最大值边界
