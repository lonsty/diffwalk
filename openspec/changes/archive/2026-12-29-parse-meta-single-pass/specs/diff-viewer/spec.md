# Spec Delta

## ADDED Requirements

### Requirement: 差异行元数据单遍解析

差异行元数据解析 SHALL 在一次遍历中探测格式并产出每行的行列号与可评论标记，MUST NOT 为探测与产出对同一批行重复执行完整解析；解析出的旧行号、新行号、可评论标记与分组结束标记 MUST 与逐格式多遍解析一致。

#### Scenario: unified 格式不重复解析
- **WHEN** 加载 delta unified 渲染的差异行
- **THEN** 每行只解析一次，行列号与 quote 与旧实现一致

#### Scenario: 格式优先级保持
- **WHEN** 差异行包含 side-by-side 或 raw unified 形态
- **THEN** 选择的解析格式与输出元数据与旧实现一致
