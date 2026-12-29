# Spec Delta

## ADDED Requirements

### Requirement: 行构造器按行宽预分配缓冲区

行渲染器 SHALL 在构造 `lineBuilder` 后按目标行宽预分配缓冲区容量（`prealloc`），减少逐段写入时的扩容次数；输出字节与宽度 MUST 与未预分配的旧实现一致。

#### Scenario: 预分配输出一致
- **WHEN** 文件树、仓库选择器或 Claude 会话行渲染一行到预分配的行构造器
- **THEN** 输出内容与行宽与旧实现完全一致

#### Scenario: 宽行与窄行都不溢出
- **WHEN** 终端较宽或较窄、行内容包含多级树轨与状态区
- **THEN** 缓冲区容量只影响分配次数，不改变行内容与截断结果
