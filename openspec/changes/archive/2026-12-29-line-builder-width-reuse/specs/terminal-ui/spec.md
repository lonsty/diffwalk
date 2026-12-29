# Spec Delta

## ADDED Requirements

### Requirement: 文件树行渲染复用行构造器增量宽度

文件树行渲染（`renderRow`）做名称裁剪与状态区布局预算时 SHALL 使用 `lineBuilder` 已增量维护的宽度，MUST NOT 通过 `vw(builder.String())` 重新扫描整串测宽；同一行内应复用该宽度值，渲染输出的字节与行宽 MUST 与旧实现一致。

#### Scenario: 名称与状态区裁剪预算一致
- **WHEN** 文件树行在宽终端或窄终端渲染目录行和文件行
- **THEN** 行内容、截断位置与总宽度与逐次 `vw(b.String())` 的旧布局一致

#### Scenario: 含图标与宽字符的行不漂移
- **WHEN** 文件名、图标或树轨包含 PUA 图标、CJK 字符或组合字符
- **THEN** 预算计算与旧实现一致，右侧改动条与状态区对齐不变

#### Scenario: grapheme 序列回退到 vw 重扫
- **WHEN** 文件名或前缀包含组合字符、ZWJ emoji、肤色修饰符或 keycap 等使 `widthOf` 与 `ansi.StringWidth` 可能不一致的序列
- **THEN** 行宽预算回退到 `vw` 重扫，布局与旧实现一致
