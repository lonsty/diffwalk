# Spec Delta

## ADDED Requirements

### Requirement: 文件树状态区与改动条避免先着色再剥离

文件树行渲染在 reviewed 或 low-attention 行显示状态统计与改动条时 SHALL 直接用纯文本构造后以弱化样式着色，MUST NOT 先生成带颜色字符串再 `stripANSI` 后重新着色；任意文件的输出字节与宽度 MUST 与旧实现完全一致。

#### Scenario: reviewed/low 行输出一致
- **WHEN** 文件行标记为 reviewed 或 low-attention，含新增/删除统计、状态字母或二进制标记
- **THEN** 状态区与改动条输出与旧 `stripANSI` 再 `faint` 路径逐字节一致
