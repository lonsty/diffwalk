# Spec Delta

## ADDED Requirements

### Requirement: 页面视图直接向框架提交行切片

页面视图装配一帧时 SHALL 把 body 行切片直接交给框架，MUST NOT 先 `strings.Join` 成字符串再由框架 `strings.Split` 还原；框架补齐/裁剪行数、限宽与页眉页脚装配结果 MUST 与旧实现逐字节一致。

#### Scenario: 各页面输出与旧实现一致
- **WHEN** 文件树、diff、帮助、ref 选择器、仓库选择器或 Claude 会话页渲染一帧
- **THEN** 输出字符串与经 Join/Split 路径的结果完全一致

#### Scenario: 行数不足或超出时补齐/裁剪一致
- **WHEN** 页面提供的行数少于或多于 body 高度
- **THEN** 框架按旧逻辑补齐/截断到 body 高度，输出行数一致
