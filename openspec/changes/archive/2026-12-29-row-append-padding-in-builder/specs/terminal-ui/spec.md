# Spec Delta

## ADDED Requirements

### Requirement: 行构造器完成行尾空格填充

行渲染器 SHALL 通过行构造器在输出前把行填充到目标宽度，MUST NOT 先调用 `String()` 再 `+= strings.Repeat(" ", pad)` 分配两次整行；输出字节与宽度 MUST 与旧实现一致。

#### Scenario: 行尾补空格输出一致
- **WHEN** 文件树、仓库选择器或 Claude 会话行渲染一行短于终端宽度的内容
- **THEN** 输出行与旧 String+Repeat 路径逐字节一致，长度等于目标宽度

#### Scenario: 行已达或超过目标宽度时不追加
- **WHEN** 行宽已达到或超过目标宽度
- **THEN** 不追加空格，输出与旧实现一致
