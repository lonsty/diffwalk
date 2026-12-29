# Spec Delta

## ADDED Requirements

### Requirement: 页眉布局与 quick 块渲染复用宽度并单 Builder 写入

页眉布局（`computeHeaderFor`）计算右侧块起始列时 SHALL 复用布局阶段已求得的 quick 块宽度与分隔符/右侧块宽度，MUST NOT 重新 `vw(quick + sep + right)` 整块扫描；quick 块渲染（`renderQuickSegs`）SHALL 用单个 `strings.Builder` 写入各段样式与文本，MUST NOT 逐段字符串拼接。`headerLayout` 各字段、`rightBlock` 字节与所有页眉布局输出 MUST 与旧实现完全一致。

#### Scenario: 页眉与 quick 区字节和布局一致
- **WHEN** 任意宽度、主题、hover/编辑态、quick 段数量与包含宽字符/CJK 标签
- **THEN** `computeHeader`/`renderHeaderWithTitle`/quick 区列范围输出与旧实现完全一致
