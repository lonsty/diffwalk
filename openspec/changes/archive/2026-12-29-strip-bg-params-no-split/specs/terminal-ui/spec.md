# Spec Delta

## ADDED Requirements

### Requirement: 高亮背景参数剥离单遍扫描不拆分字段

行高亮重写 SGR 序列剥离背景参数时 SHALL 按 `;`/`:` 边界单遍扫描参数串，MUST NOT 用 `strings.Split`/`SplitN` 为每个参数分配字段切片；保留参数与 reset 判定结果 MUST 与旧实现逐输入一致。

#### Scenario: 各类 SGR 参数剥离结果一致
- **WHEN** 高亮行包含普通属性、256 色/真彩色前景（38/58）、背景（48/49）、reset（0/空参数）、扩展颜色参数与非法字段
- **THEN** 剥离后的保留参数与 reset 判定与旧实现完全一致，高亮输出不变
