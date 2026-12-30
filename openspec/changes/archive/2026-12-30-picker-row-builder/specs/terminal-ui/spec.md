# Spec Delta

## ADDED Requirements

### Requirement: 仓库选择与 Claude 会话列表行渲染走 lineBuilder 并保持字节一致

repository picker 行（`renderRepoRow`）与 Claude 会话选择行（`renderClaudeRow`）MUST 通过 `lineBuilder` 写入固定前缀、图标、名称、分支/状态段并复用增量宽度与缓存 SGR 前缀；输出（含目录/仓库行、图标开关、分支/分离/空仓库/错误状态、选中/悬停背景、长名称与窄终端裁剪、中文/emoji）MUST 与旧字符串拼接实现逐字节一致。

#### Scenario: 行输出逐字节一致
- **WHEN** 对同一行状态分别调用新实现与旧参考实现渲染 repo/Claude 行
- **THEN** 在所有主题、图标开关、宽度、选中/悬停与状态组合下字符串完全相等

#### Scenario: 行渲染分配不增加
- **WHEN** 运行对应行渲染 benchmark
- **THEN** 每次分配不高于旧参考实现且输出字节不变
