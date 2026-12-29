# Spec Delta

## ADDED Requirements

### Requirement: 树行固定前缀、状态 token 与 diffBar 直写行 Builder

文件树行渲染（`renderRow`）SHALL 将目录行/文件行的彩色文本、加粗彩色文本、状态 token 与 diff 变更条直接写入行 builder（或预计算宽度后复用），MUST NOT 为固定前缀/状态字母/变更条构造中间字符串后再二次扫描或 `fill`；名称与截断后的名称宽度 MUST 优先使用简单宽度快速路径（非简单 rune 回退 `vw`）。行输出字节、布局与宽度 MUST 与旧实现逐字节一致。

#### Scenario: 各类行输出与旧实现逐字节一致
- **WHEN** 目录行、文件行（含 reviewed/low/comment/outdated 状态、选中与 hover、不同宽度/主题/图标开关）以及 diff 变更条
- **THEN** `renderRow` 输出与旧实现逐字节一致，且 `BenchmarkTreeView` 分配减少
