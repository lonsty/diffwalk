# Spec Delta

## ADDED Requirements

### Requirement: 行状态区宽度复用简单扫描与右对齐宽度

文件树行状态区（`renderRow`）计算整区宽度与窄宽度截断后的宽度 SHALL 复用 `widthOfSimple` 的单遍扫描结果（`simple` 为真直接取宽度，否则回退 `vw`），MUST NOT 对简单状态区重复调用 `vw`；右对齐 SHALL 使用已知宽度，MUST NOT 再次扫描整区。补充私用区（0xF0000..0xFFFFD，含 Nerd Font 图标 U+F0189）MUST 视为简单宽度 rune，宽度为 1。状态区文本、右对齐位置与裁剪输出 MUST 与旧实现逐字节一致。

#### Scenario: 各类行与宽度下状态区输出一致
- **WHEN** 文件行包含 reviewed、comment count（含 Nerd Font 评论图标与关闭图标回退）、outdated 警告、low、diff stat 任意组合，以及不同宽度、主题与图标开关
- **THEN** 整区文本、右对齐位置、裁剪/丢弃顺序与旧实现完全一致
