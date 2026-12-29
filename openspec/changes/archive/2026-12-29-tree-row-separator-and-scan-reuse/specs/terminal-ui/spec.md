# Spec Delta

## ADDED Requirements

### Requirement: 单 token 状态区不构造分隔符且不测分隔符宽度

文件树行渲染（`renderRow`）在状态区只有一个 token（包括 fit 后仅剩一个 token）时 SHALL 跳过 `fg(Faint, " · ")` 分隔符的构造与宽度测量，MUST NOT 为此分配或扫描未使用的分隔符串；多 token 时行为不变。行输出字节与布局 MUST 与旧实现一致。

#### Scenario: 单 token 与多 token 行输出一致
- **WHEN** 文件行只有 diff stat 一个 token，或含 reviewed/comment/low 多 token，任意宽度/主题/图标
- **THEN** `renderRow` 输出与旧实现逐字节一致，且单 token 行不再构造分隔符
